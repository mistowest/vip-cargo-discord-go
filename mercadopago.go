package main

import (
 "bytes"
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "net/http"
 "time"

 "github.com/bwmarrin/discordgo"
)
type mpItem struct {Title string `json:"title"`;Quantity int `json:"quantity"`;Currency string `json:"currency_id"`;UnitPrice float64 `json:"unit_price"`}
type preferenceRequest struct {Items []mpItem `json:"items"`;ExternalReference string `json:"external_reference"`}
type preferenceResponse struct {ID string `json:"id"`;InitPoint string `json:"init_point"`}
func newPaymentReference(userID,planKey string) (string,error) {
 b:=make([]byte,16);if _,err:=rand.Read(b);err!=nil{return "",err}
 return userID+":"+planKey+":"+hex.EncodeToString(b),nil
}
func (a *App) startPurchase(i *discordgo.InteractionCreate,key string) {
 _=a.session.InteractionRespond(i.Interaction,&discordgo.InteractionResponse{Type:discordgo.InteractionResponseDeferredChannelMessageWithSource,Data:&discordgo.InteractionResponseData{Flags:discordgo.MessageFlagsEphemeral}})
 if i.Member==nil||i.Member.User==nil{a.editPurchaseResponse(i,"Não consegui identificar sua conta Discord.",true);return}
 planValue,ok:=findPlan(a.db,key);var plan *Plan;if ok{plan=&planValue}
 if plan==nil{a.respond(i,"Plano inválido.",true);return}
 if a.cfg.MercadoPagoToken==""{a.respond(i,"Mercado Pago ainda não foi configurado.",true);return}
 ref,err:=newPaymentReference(i.Member.User.ID,plan.Key);if err!=nil{a.respond(i,"Não consegui iniciar a compra. Tente novamente.",true);return}
 result,err:=a.db.Exec("INSERT INTO payments(external_reference,user_id,plan_key,status) VALUES(?,?,?,'pending')",ref,i.Member.User.ID,plan.Key)
 if err!=nil{a.respond(i,"Não consegui registrar sua compra. Tente novamente.",true);return}
 rowID,_:=result.LastInsertId()
 req:=preferenceRequest{ExternalReference:ref,Items:[]mpItem{{Title:plan.Name,Quantity:1,Currency:"BRL",UnitPrice:float64(plan.PriceCents)/100}}}
 body,_:=json.Marshal(req)
 httpReq,err:=http.NewRequest("POST","https://api.mercadopago.com/checkout/preferences",bytes.NewReader(body))
 if err!=nil{_,_=a.db.Exec("UPDATE payments SET status='failed' WHERE id=?",rowID);a.respond(i,"Erro ao preparar o checkout.",true);return}
 httpReq.Header.Set("Authorization","Bearer "+a.cfg.MercadoPagoToken)
 httpReq.Header.Set("Content-Type","application/json")
 httpReq.Header.Set("X-Idempotency-Key",ref)
 resp,err:=(&http.Client{Timeout:15*time.Second}).Do(httpReq)
 if err!=nil{_,_=a.db.Exec("UPDATE payments SET status='failed' WHERE id=?",rowID);a.respond(i,"Erro ao conectar ao Mercado Pago. Tente novamente.",true);return}
 defer resp.Body.Close()
 if resp.StatusCode<200||resp.StatusCode>=300{_,_=a.db.Exec("UPDATE payments SET status='failed' WHERE id=?",rowID);a.respond(i,"Mercado Pago não conseguiu criar o checkout. Tente novamente.",true);return}
 var out preferenceResponse
 if json.NewDecoder(resp.Body).Decode(&out)!=nil||out.InitPoint==""{_,_=a.db.Exec("UPDATE payments SET status='failed' WHERE id=?",rowID);a.respond(i,"Resposta inválida do Mercado Pago.",true);return}
 a.respond(i,fmt.Sprintf("Checkout do **%s**:\n%s\n\nO cargo será liberado após a confirmação do pagamento.",plan.Name,out.InitPoint),true)
}
