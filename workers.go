package main

import (
 "context"
 "database/sql"
 "encoding/json"
 "fmt"
 "net/http"
 "net/url"
 "time"
)

type paymentSearchResult struct {
 Results []struct {
  ID int64 `json:"id"`
  Status string `json:"status"`
  ExternalReference string `json:"external_reference"`
  TransactionAmount float64 `json:"transaction_amount"`
  CurrencyID string `json:"currency_id"`
 } `json:"results"`
}
func (a *App) paymentWorker(ctx context.Context) {
 interval:=a.cfg.PollInterval;if interval<time.Second{interval=10*time.Second}
 ticker:=time.NewTicker(interval);defer ticker.Stop()
 a.processApprovedRoleGrants()
 for {select{case <-ctx.Done():return;case <-ticker.C:
  rows,err:=a.db.Query("SELECT id,user_id,plan_key,external_reference FROM payments WHERE status='pending' AND external_reference IS NOT NULL")
  if err==nil {
   type pendingRow struct{id int64;user,plan,ref string};var list []pendingRow
   for rows.Next(){var x pendingRow;if rows.Scan(&x.id,&x.user,&x.plan,&x.ref)==nil{list=append(list,x)}};rows.Close()
   for _,p:=range list{a.checkPayment(p.id,p.user,p.plan,p.ref)}
  }
  a.processApprovedRoleGrants()
 }}
}
func (a *App) checkPayment(rowID int64,userID,planKey,ref string) {
 u:="https://api.mercadopago.com/v1/payments/search?external_reference="+url.QueryEscape(ref)+"&sort=date_created&criteria=desc&limit=10"
 req,err:=http.NewRequest("GET",u,nil);if err!=nil{return};req.Header.Set("Authorization","Bearer "+a.cfg.MercadoPagoToken)
 resp,err:=(&http.Client{Timeout:12*time.Second}).Do(req);if err!=nil{return};defer resp.Body.Close()
 if resp.StatusCode!=http.StatusOK{return}
 var result paymentSearchResult;if json.NewDecoder(resp.Body).Decode(&result)!=nil{return}
 var plan *Plan;for n:=range defaultPlans{if defaultPlans[n].Key==planKey{plan=&defaultPlans[n];break}};if plan==nil{return}
 for _,pay:=range result.Results {
  if pay.Status!="approved"||pay.ExternalReference!=ref||pay.CurrencyID!="BRL"||pay.TransactionAmount!=float64(plan.PriceCents)/100{continue}
  a.activatePayment(rowID,userID,planKey,fmt.Sprint(pay.ID));return
 }
}
func (a *App) activatePayment(rowID int64,userID,planKey,paymentID string) {
 tx,err:=a.db.Begin();if err!=nil{return};defer tx.Rollback()
 res,err:=tx.Exec("UPDATE payments SET status='approved',payment_id=? WHERE id=? AND status='pending'",paymentID,rowID);if err!=nil{return}
 changed,_:=res.RowsAffected();if changed==0{return}
 var days int;for _,p:=range defaultPlans{if p.Key==planKey{days=p.Days;break}}
 if days==0 {
  _,err=tx.Exec("INSERT INTO vip_members(user_id,expires_at) VALUES(?,NULL) ON CONFLICT(user_id) DO UPDATE SET expires_at=NULL",userID)
 } else {
  now:=time.Now().UTC()
  var old sql.NullString
  scanErr:=tx.QueryRow("SELECT expires_at FROM vip_members WHERE user_id=?",userID).Scan(&old)
  if scanErr==nil&&old.Valid {
   if parsed,e:=time.Parse("2006-01-02 15:04:05",old.String);e==nil&&parsed.After(now){now=parsed}
   if parsed,e:=time.Parse(time.RFC3339,old.String);e==nil&&parsed.After(now){now=parsed}
  }
  expiry:=now.Add(time.Duration(days)*24*time.Hour).Format("2006-01-02 15:04:05")
  _,err=tx.Exec("INSERT INTO vip_members(user_id,expires_at) VALUES(?,?) ON CONFLICT(user_id) DO UPDATE SET expires_at=excluded.expires_at",userID,expiry)
 }
 if err!=nil{return}
 if tx.Commit()!=nil{return}
}
func (a *App) processApprovedRoleGrants() {
 if a.cfg.GuildID==""||a.cfg.VIPRoleID==""{return}
 rows,err:=a.db.Query("SELECT id,user_id FROM payments WHERE status='approved' AND role_granted=0");if err!=nil{return}
 type grant struct{id int64;user string};var list []grant
 for rows.Next(){var g grant;if rows.Scan(&g.id,&g.user)==nil{list=append(list,g)}};rows.Close()
 for _,g:=range list {
  if err:=a.session.GuildMemberRoleAdd(a.cfg.GuildID,g.user,a.cfg.VIPRoleID);err==nil{_,_=a.db.Exec("UPDATE payments SET role_granted=1 WHERE id=? AND status='approved'",g.id)}
 }
}
func (a *App) expiryWorker(ctx context.Context) {
 ticker:=time.NewTicker(time.Minute);defer ticker.Stop()
 for {select{case <-ctx.Done():return;case <-ticker.C:
  rows,err:=a.db.Query("SELECT user_id FROM vip_members WHERE expires_at IS NOT NULL AND datetime(expires_at)<=datetime('now')")
  if err!=nil{continue};var users []string
  for rows.Next(){var u string;if rows.Scan(&u)==nil{users=append(users,u)}};rows.Close()
  for _,u:=range users {
   if a.cfg.VIPRoleID!=""&&a.cfg.GuildID!=""{if err:=a.session.GuildMemberRoleRemove(a.cfg.GuildID,u,a.cfg.VIPRoleID);err!=nil{continue}}
   _,_=a.db.Exec("DELETE FROM vip_members WHERE user_id=? AND expires_at IS NOT NULL AND datetime(expires_at)<=datetime('now')",u)
  }
 }}
}
