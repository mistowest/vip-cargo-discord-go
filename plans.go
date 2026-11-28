package main

import (
 "database/sql"
 "fmt"
 "strconv"
)

type Plan struct {Key,Name,Description string;Days int;PriceCents,OriginalCents int}
var defaultPlans=[]Plan{
 {Key:"monthly",Name:"VIP Mensal",Description:"Acesso VIP por 30 dias.",Days:30,PriceCents:599,OriginalCents:1020},
 {Key:"quarterly",Name:"VIP Trimestral",Description:"Acesso VIP por 90 dias.",Days:90,PriceCents:2299,OriginalCents:3970},
 {Key:"annual",Name:"VIP Anual",Description:"Acesso VIP por 365 dias.",Days:365,PriceCents:4999,OriginalCents:7990},
 {Key:"lifetime",Name:"VIP Vitalício",Description:"Acesso VIP permanente.",Days:0,PriceCents:13999,OriginalCents:18999},
}
func money(cents int) string{return fmt.Sprintf("R$ %.2f",float64(cents)/100)}
func plansFromDB(db *sql.DB) []Plan {
 out:=append([]Plan(nil),defaultPlans...)
 for i:=range out {
  key:="plan."+out[i].Key+"."
  out[i].Name=setting(db,key+"name",out[i].Name)
  out[i].Description=setting(db,key+"description",out[i].Description)
  if n,e:=strconv.Atoi(setting(db,key+"price",""));e==nil&&n>0{out[i].PriceCents=n}
  if n,e:=strconv.Atoi(setting(db,key+"original",""));e==nil&&n>0{out[i].OriginalCents=n}
  if n,e:=strconv.Atoi(setting(db,key+"days",""));e==nil&&n>=0{out[i].Days=n}
 }
 return out
}
func findPlan(db *sql.DB,key string)(Plan,bool){for _,p:=range plansFromDB(db){if p.Key==key{return p,true}};return Plan{},false}
