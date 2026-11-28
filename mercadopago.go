package main

import (
 "bytes"
 "encoding/json"
 "fmt"
 "net/http"
 "time"
 "github.com/bwmarrin/discordgo"
)
type mpItem struct {Title string `json:"title"`;Quantity int `json:"quantity"`;Currency string `json:"currency_id"`;UnitPrice float64 `json:"unit_price"`}
type preferenceRequest struct {Items []mpItem `json:"items"`;ExternalReference string `json:"external_reference"`}
type preferenceResponse struct {ID string `json:"id"`;InitPoint string `json:"init_point"`}
func (a *App) startPurchase(i *discordgo.InteractionCreate,key string) {
 var plan *Plan;for n:=range defaultPlans{if defaultPlans[n].Key==key{plan=&defaultPlans[n];break}}
 if plan==nil{a.respond(i,"Plano inválido.",true);return}
 if a.cfg.MercadoPagoToken==""{a.respond(i,"Mercado Pago ainda não foi configurado.",true);return}
 req:=preferenceRequest{ExternalReference:i.Member.User.ID+":"+plan.Key,Items:[]mpItem{{Title:plan.Name,Quantity:1,Currency:"BRL",UnitPrice:float64(plan.PriceCents)/100}}}
 body,_:=json.Marshal(req);httpReq,_:=http.NewRequest("POST","https://api.mercadopago.com/checkout/preferences",bytes.NewReader(body))
 httpReq.Header.Set("Authorization","Bearer "+a.cfg.MercadoPagoToken);httpReq.Header.Set("Content-Type","application/json")
 resp,err:=(&http.Client{Timeout:15*time.Second}).Do(httpReq);if err!=nil{a.respond(i,"Erro ao criar pagamento. Tente novamente.",true);return};defer resp.Body.Close()
 if resp.StatusCode<200||resp.StatusCode>=300{a.respond(i,"Mercado Pago recusou a criação do checkout.",true);return}
 var out preferenceResponse;if json.NewDecoder(resp.Body).Decode(&out)!=nil||out.InitPoint==""{a.respond(i,"Resposta inválida do Mercado Pago.",true);return}
 _,_=a.db.Exec("INSERT INTO payments(user_id,plan_key,status) VALUES(?,?,?)",i.Member.User.ID,plan.Key,"pending")
 a.respond(i,fmt.Sprintf("Checkout do %s: %s\nApós o pagamento aprovado, o cargo será liberado.",plan.Name,out.InitPoint),true)
}
