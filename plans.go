package main

import "fmt"

type Plan struct {Key,Name,Description string;Days int;PriceCents,OriginalCents int}
var defaultPlans=[]Plan{
 {Key:"monthly",Name:"VIP Mensal",Description:"Acesso VIP por 30 dias.",Days:30,PriceCents:599,OriginalCents:1020},
 {Key:"quarterly",Name:"VIP Trimestral",Description:"Acesso VIP por 90 dias.",Days:90,PriceCents:2299,OriginalCents:3970},
 {Key:"annual",Name:"VIP Anual",Description:"Acesso VIP por 365 dias.",Days:365,PriceCents:4999,OriginalCents:7990},
 {Key:"lifetime",Name:"VIP Vitalício",Description:"Acesso VIP permanente.",Days:0,PriceCents:13999,OriginalCents:18999},
}
func money(cents int) string{return fmt.Sprintf("R$ %.2f",float64(cents)/100)}
func plansFromDB(db interface{QueryRow(query string,args ...any)*sql.Row}) []Plan {return nil}
