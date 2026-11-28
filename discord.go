package main

import (
 "database/sql"
 "fmt"
 "net/url"
 "strings"
 "time"

 "github.com/bwmarrin/discordgo"
)

func (a *App) registerCommands() error {
 opt:=func(t discordgo.ApplicationCommandOptionType,name,desc string,required bool)*discordgo.ApplicationCommandOption {
  return &discordgo.ApplicationCommandOption{Type:t,Name:name,Description:desc,Required:required}
 }
 planChoices:=[]*discordgo.ApplicationCommandOptionChoice{}
 for _,p:=range defaultPlans {planChoices=append(planChoices,&discordgo.ApplicationCommandOptionChoice{Name:p.Name,Value:p.Key})}
 planOpt:=opt(discordgo.ApplicationCommandOptionString,"plano","Plano que deseja editar",true);planOpt.Choices=planChoices

 panel:=opt(discordgo.ApplicationCommandOptionSubCommand,"painel","Publicar ou atualizar o painel VIP",false)
 status:=opt(discordgo.ApplicationCommandOptionSubCommand,"status","Consultar seu acesso VIP",false)
 desc:=opt(discordgo.ApplicationCommandOptionSubCommand,"descricao","Alterar a descrição do painel",false)
 desc.Options=[]*discordgo.ApplicationCommandOption{opt(discordgo.ApplicationCommandOptionString,"texto","Nova descrição",true)}
 title:=opt(discordgo.ApplicationCommandOptionSubCommand,"titulo","Alterar o título do painel",false)
 title.Options=[]*discordgo.ApplicationCommandOption{opt(discordgo.ApplicationCommandOptionString,"texto","Novo título",true)}
 channel:=opt(discordgo.ApplicationCommandOptionSubCommand,"canal","Definir o canal do painel",false)
 ch:=opt(discordgo.ApplicationCommandOptionChannel,"canal","Canal de texto para o painel",true)
 ch.ChannelTypes=[]discordgo.ChannelType{discordgo.ChannelTypeGuildText}
 channel.Options=[]*discordgo.ApplicationCommandOption{ch}
 imageCmd:=opt(discordgo.ApplicationCommandOptionSubCommand,"imagem","Definir banner/imagem do painel",false)
 imageCmd.Options=[]*discordgo.ApplicationCommandOption{opt(discordgo.ApplicationCommandOptionString,"url","URL HTTPS da imagem",true)}
 plan:=opt(discordgo.ApplicationCommandOptionSubCommand,"plano","Editar nome, descrição e preços de um plano",false)
 plan.Options=[]*discordgo.ApplicationCommandOption{
  planOpt,
  opt(discordgo.ApplicationCommandOptionString,"nome","Nome exibido no painel",false),
  opt(discordgo.ApplicationCommandOptionString,"descricao","Descrição do plano",false),
  opt(discordgo.ApplicationCommandOptionNumber,"preco","Preço promocional em reais",false),
  opt(discordgo.ApplicationCommandOptionNumber,"preco_original","Preço original em reais",false),
  opt(discordgo.ApplicationCommandOptionInteger,"dias","Duração do plano em dias (mínimo 1)",false),
 }
 cmd:=&discordgo.ApplicationCommand{Name:"vip",Description:"Painel e planos VIP",Options:[]*discordgo.ApplicationCommandOption{panel,status,desc,title,channel,imageCmd,plan}}
 _,err:=a.session.ApplicationCommandCreate(a.session.State.User.ID,a.cfg.GuildID,cmd)
 return err
}
func (a *App) onInteraction(s *discordgo.Session,i *discordgo.InteractionCreate) {
 switch i.Type {
 case discordgo.InteractionApplicationCommand:
  data:=i.ApplicationCommandData()
  if data.Name!="vip"||len(data.Options)==0{return}
  sub:=data.Options[0]
  switch sub.Name {
  case "status":a.showVIPStatus(i)
  case "painel":
   if !a.isAdmin(i){a.respond(i,"Apenas administradores podem publicar o painel.",true);return}
   a.publishPanel(i)
  case "descricao","titulo","canal","imagem","plano":
   if !a.isAdmin(i){a.respond(i,"Apenas administradores podem configurar o painel.",true);return}
   a.configurePanel(i,sub)
  }
 case discordgo.InteractionMessageComponent:
  id:=i.MessageComponentData().CustomID
  if strings.HasPrefix(id,"buy:"){a.startPurchase(i,strings.TrimPrefix(id,"buy:"))}
 }
}
func (a *App) configurePanel(i *discordgo.InteractionCreate,sub *discordgo.ApplicationCommandInteractionDataOption) {
 switch sub.Name {
 case "descricao":
  textValue:=sub.Options[0].StringValue();if len(textValue)>2500{a.respond(i,"A descrição principal deve ter até 2500 caracteres.",true);return}
  if err:=setSetting(a.db,"panel_description",textValue);err!=nil{a.respond(i,"Falha ao salvar descrição.",true);return}
  a.respond(i,"Descrição salva. Use /vip painel para atualizar a vitrine.",true)
 case "titulo":
  textValue:=sub.Options[0].StringValue();if len(textValue)>200{a.respond(i,"O título deve ter até 200 caracteres.",true);return}
  if err:=setSetting(a.db,"panel_title",textValue);err!=nil{a.respond(i,"Falha ao salvar título.",true);return}
  a.respond(i,"Título salvo. Use /vip painel para atualizar a vitrine.",true)
 case "canal":
  selected:=sub.Options[0].ChannelValue(a.session)
  if selected==nil{a.respond(i,"Canal inválido.",true);return}
  if err:=setSetting(a.db,"panel_channel",selected.ID);err!=nil{a.respond(i,"Falha ao salvar canal.",true);return}
  a.respond(i,"Canal salvo. Use /vip painel para publicar ou atualizar a vitrine.",true)
 case "imagem":
  raw:=sub.Options[0].StringValue()
  parsed,err:=url.ParseRequestURI(raw)
  if err!=nil||parsed.Scheme!="https"||parsed.Host==""{a.respond(i,"Informe uma URL HTTPS válida para a imagem.",true);return}
  if err:=setSetting(a.db,"panel_image",raw);err!=nil{a.respond(i,"Falha ao salvar imagem.",true);return}
  a.respond(i,"Imagem salva. Use /vip painel para atualizar a vitrine.",true)
 case "plano":
  key:=sub.Options[0].StringValue()
  p,ok:=findPlan(a.db,key);if !ok{a.respond(i,"Plano inválido.",true);return}
  for _,o:=range sub.Options[1:] {
   switch o.Name {
   case "nome":p.Name=o.StringValue()
   case "descricao":p.Description=o.StringValue()
   case "preco":p.PriceCents=int(o.FloatValue()*100+0.5)
   case "preco_original":p.OriginalCents=int(o.FloatValue()*100+0.5)
   case "dias":p.Days=int(o.IntValue())
   }
  }
  if len(p.Name)>80||len(p.Description)>500||p.Days<1||p.PriceCents<1||p.PriceCents>100000000||p.OriginalCents<p.PriceCents||p.OriginalCents>100000000{a.respond(i,"O preço promocional deve ser maior que zero e não pode superar o preço original.",true);return}
  prefix:="plan."+p.Key+"."
  values:=map[string]string{"name":p.Name,"description":p.Description,"price":fmt.Sprint(p.PriceCents),"original":fmt.Sprint(p.OriginalCents),"days":fmt.Sprint(p.Days)}
  for key,value:=range values {if err:=setSetting(a.db,prefix+key,value);err!=nil{a.respond(i,"Falha ao salvar configuração do plano.",true);return}}
  a.respond(i,"Plano atualizado. Use /vip painel para atualizar a vitrine.",true)
 }
}
func (a *App) publishPanel(i *discordgo.InteractionCreate) {
 desc:=setting(a.db,"panel_description","Escolha seu plano VIP e conclua o pagamento com segurança pelo Mercado Pago.")
 embed:=&discordgo.MessageEmbed{Title:setting(a.db,"panel_title","Planos VIP"),Description:desc,Color:0x6D4AFF,Footer:&discordgo.MessageEmbedFooter{Text:"Checkout seguro via Mercado Pago"}}
 if imageURL:=setting(a.db,"panel_image","");imageURL!="" {embed.Image=&discordgo.MessageEmbedImage{URL:imageURL}}
 plans:=plansFromDB(a.db)
 for _,p:=range plans {priceLine:="**"+money(p.PriceCents)+"**";if p.OriginalCents>p.PriceCents{priceLine="~~"+money(p.OriginalCents)+"~~ "+priceLine};embed.Fields=append(embed.Fields,&discordgo.MessageEmbedField{Name:p.Name,Value:priceLine+"\n"+p.Description,Inline:false})}
 comps:=[]discordgo.MessageComponent{}
 for _,p:=range plans {comps=append(comps,discordgo.Button{Label:p.Name+" · "+money(p.PriceCents),Style:discordgo.PrimaryButton,CustomID:"buy:"+p.Key})}
 rows:=[]discordgo.MessageComponent{}
 for start:=0;start<len(comps);start+=2 {end:=start+2;if end>len(comps){end=len(comps)};rows=append(rows,discordgo.ActionsRow{Components:comps[start:end]})}
 channel:=setting(a.db,"panel_channel",a.cfg.VIPChannelID);if channel==""{channel=i.ChannelID}
 messageID:=setting(a.db,"panel_message_id","")
 var message *discordgo.Message
 var err error
 if messageID!="" {message,err=a.session.ChannelMessageEditComplex(&discordgo.MessageEdit{ID:messageID,Channel:channel,Embeds:&[]*discordgo.MessageEmbed{embed},Components:&rows})}
 if messageID==""||err!=nil {message,err=a.session.ChannelMessageSendComplex(channel,&discordgo.MessageSend{Embeds:[]*discordgo.MessageEmbed{embed},Components:rows})}
 if err!=nil {a.respond(i,"Falha ao publicar painel: "+err.Error(),true);return}
 _=setSetting(a.db,"panel_message_id",message.ID)
 a.respond(i,"Painel VIP publicado ou atualizado em <#"+channel+">.",true)
}
func (a *App) isAdmin(i *discordgo.InteractionCreate) bool {
 if i.Member==nil{return false}
 if i.Member.Permissions&discordgo.PermissionAdministrator!=0{return true}
 if a.cfg.AdminRoleID!="" {for _,r:=range i.Member.Roles {if r==a.cfg.AdminRoleID{return true}}}
 return false
}
func (a *App) respond(i *discordgo.InteractionCreate,msg string,ephemeral bool) {
 flags:=discordgo.MessageFlags(0);if ephemeral{flags=discordgo.MessageFlagsEphemeral}
 _=a.session.InteractionRespond(i.Interaction,&discordgo.InteractionResponse{Type:discordgo.InteractionResponseChannelMessageWithSource,Data:&discordgo.InteractionResponseData{Content:msg,Flags:flags}})
}
func (a *App) editPurchaseResponse(i *discordgo.InteractionCreate,msg string) {
 _,_=a.session.InteractionResponseEdit(i.Interaction,&discordgo.WebhookEdit{Content:&msg})
}

func (a *App) showVIPStatus(i *discordgo.InteractionCreate) {
 if i.Member==nil||i.Member.User==nil{a.respond(i,"Não consegui identificar sua conta.",true);return}
 rows,err:=a.db.Query("SELECT plan_key,expires_at FROM vip_entitlements WHERE user_id=? ORDER BY plan_key",i.Member.User.ID)
 if err!=nil{a.respond(i,"Não consegui consultar seu status VIP.",true);return}
 defer rows.Close()
 lines:=[]string{}
 for rows.Next(){
  var key string;var expiry sql.NullString
  if rows.Scan(&key,&expiry)!=nil{continue}
  plan,ok:=findPlan(a.db,key);name:=key;if ok{name=plan.Name}
  if !expiry.Valid{lines=append(lines,"**"+name+"** — acesso permanente (registro anterior)");continue}
  parsed,e:=time.Parse("2006-01-02 15:04:05",expiry.String);if e!=nil{parsed,e=time.Parse(time.RFC3339,expiry.String)}
  if e!=nil{lines=append(lines,"**"+name+"** — validade não identificada");continue}
  if time.Now().After(parsed){continue}
  lines=append(lines,"**"+name+"** — até "+parsed.UTC().Format("02/01/2006 15:04 UTC"))
 }
 if err:=rows.Err();err!=nil{a.respond(i,"Erro ao consultar seus VIPs.",true);return}
 if len(lines)==0{a.respond(i,"Você não possui VIP ativo no momento. Confira o painel para adquirir um plano.",true);return}
 a.respond(i,"Seus VIPs ativos:\n"+strings.Join(lines,"\n"),true)
}
