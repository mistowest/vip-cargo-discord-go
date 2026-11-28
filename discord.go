package main

import (
 "fmt"
 "strings"
 "github.com/bwmarrin/discordgo"
)

func (a *App) registerCommands() error {
 panel:=&discordgo.ApplicationCommandOption{Type:discordgo.ApplicationCommandOptionSubCommand,Name:"painel",Description:"Publicar a vitrine VIP"}
 desc:=&discordgo.ApplicationCommandOption{Type:discordgo.ApplicationCommandOptionSubCommand,Name:"descricao",Description:"Alterar a descrição do painel",Options:[]*discordgo.ApplicationCommandOption{{Type:discordgo.ApplicationCommandOptionString,Name:"texto",Description:"Nova descrição",Required:true}}}
 cmd:=&discordgo.ApplicationCommand{Name:"vip",Description:"Acessar os planos VIP",Options:[]*discordgo.ApplicationCommandOption{panel,desc}}
 _,err:=a.session.ApplicationCommandCreate(a.session.State.User.ID,a.cfg.GuildID,cmd)
 return err
}
func (a *App) onInteraction(s *discordgo.Session,i *discordgo.InteractionCreate) {
 switch i.Type {
 case discordgo.InteractionApplicationCommand:
  data:=i.ApplicationCommandData();if data.Name!="vip"{return}
  if len(data.Options)==0{a.respond(i,"Use /vip painel para ver os planos.",true);return}
  switch data.Options[0].Name {
  case "painel":a.publishPanel(i)
  case "descricao":
   if !a.isAdmin(i){a.respond(i,"Somente administradores podem alterar o painel.",true);return}
   desc:=data.Options[0].Options[0].StringValue()
   if err:=setSetting(a.db,"panel_description",desc);err!=nil{a.respond(i,"Não foi possível salvar.",true);return}
   a.respond(i,"Descrição salva. Use /vip painel para publicar a vitrine atualizada.",true)
  }
 case discordgo.InteractionMessageComponent:
  id:=i.MessageComponentData().CustomID;if strings.HasPrefix(id,"buy:"){a.startPurchase(i,strings.TrimPrefix(id,"buy:"))}
 }
}
func (a *App) publishPanel(i *discordgo.InteractionCreate) {
 desc:=setting(a.db,"panel_description","Escolha seu plano VIP e conclua o pagamento com segurança pelo Mercado Pago.")
 embed:=&discordgo.MessageEmbed{Title:setting(a.db,"panel_title","Planos VIP"),Description:desc,Color:0x6D4AFF}
 for _,p:=range defaultPlans{embed.Fields=append(embed.Fields,&discordgo.MessageEmbedField{Name:p.Name,Value:fmt.Sprintf("~~%s~~ **%s**\n%s",money(p.OriginalCents),money(p.PriceCents),p.Description),Inline:false})}
 comps:=[]discordgo.MessageComponent{}
 for _,p:=range defaultPlans{comps=append(comps,discordgo.Button{Label:p.Name+" · "+money(p.PriceCents),Style:discordgo.PrimaryButton,CustomID:"buy:"+p.Key})}
 rows:=[]discordgo.MessageComponent{}
 for start:=0;start<len(comps);start+=2{end:=start+2;if end>len(comps){end=len(comps)};rows=append(rows,discordgo.ActionsRow{Components:comps[start:end]})}
 channel:=a.cfg.VIPChannelID;if channel==""{channel=i.ChannelID}
 _,err:=a.session.ChannelMessageSendComplex(channel,&discordgo.MessageSend{Embeds:[]*discordgo.MessageEmbed{embed},Components:rows})
 if err!=nil{a.respond(i,"Falha ao publicar o painel: "+err.Error(),true);return}
 a.respond(i,"Painel VIP publicado em <#"+channel+">.",true)
}
func (a *App) isAdmin(i *discordgo.InteractionCreate) bool {
 if i.Member==nil{return false}
 if i.Member.Permissions&discordgo.PermissionAdministrator!=0{return true}
 if a.cfg.AdminRoleID!=""{for _,r:=range i.Member.Roles{if r==a.cfg.AdminRoleID{return true}}}
 return false
}
func (a *App) respond(i *discordgo.InteractionCreate,msg string,ephemeral bool) {
 flags:=discordgo.MessageFlags(0);if ephemeral{flags=discordgo.MessageFlagsEphemeral}
 _=a.session.InteractionRespond(i.Interaction,&discordgo.InteractionResponse{Type:discordgo.InteractionResponseChannelMessageWithSource,Data:&discordgo.InteractionResponseData{Content:msg,Flags:flags}})
}
