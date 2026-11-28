package main

import (
 "context"
 "encoding/json"
 "fmt"
 "net/http"
 "net/url"
 "os"
 "path/filepath"
 "time"
)

func (a *App) paymentWorker(ctx context.Context) {
 ticker:=time.NewTicker(a.cfg.PollInterval);defer ticker.Stop()
 for {select{case <-ctx.Done():return;case <-ticker.C:
  rows,err:=a.db.Query("SELECT id,user_id,plan_key FROM payments WHERE status='pending'");if err!=nil{continue}
  type row struct{id int;user,plan string};var pending []row
  for rows.Next(){var x row;if rows.Scan(&x.id,&x.user,&x.plan)==nil{pending=append(pending,x)}};rows.Close()
  for _,p:=range pending {a.checkPayment(p.id,p.user,p.plan)}
 }}
}
func (a *App) checkPayment(rowID int,userID,planKey string) {
 ref:=userID+":"+planKey
 u:="https://api.mercadopago.com/v1/payments/search?external_reference="+url.QueryEscape(ref)+"&sort=date_created&criteria=desc&limit=1"
 req,_:=http.NewRequest("GET",u,nil);req.Header.Set("Authorization","Bearer "+a.cfg.MercadoPagoToken)
 resp,err:=(&http.Client{Timeout:12*time.Second}).Do(req);if err!=nil{return};defer resp.Body.Close()
 var result struct{Results []struct{ID int64 `json:"id"`;Status string `json:"status"`;ExternalReference string `json:"external_reference"`} `json:"results"`}
 if resp.StatusCode!=200||json.NewDecoder(resp.Body).Decode(&result)!=nil||len(result.Results)==0{return}
 pay:=result.Results[0];if pay.Status!="approved"||pay.ExternalReference!=ref{return}
 res,err:=a.db.Exec("UPDATE payments SET status='approved',payment_id=? WHERE id=? AND status='pending'",fmt.Sprint(pay.ID),rowID);if err!=nil{return}
 n,_:=res.RowsAffected();if n==0{return}
 var days int;for _,p:=range defaultPlans{if p.Key==planKey{days=p.Days}}
 var expiration any
 if days>0 {now:=time.Now().UTC();var old time.Time;err:=a.db.QueryRow("SELECT expires_at FROM vip_members WHERE user_id=?",userID).Scan(&old);if err==nil&&old.After(now){now=old};expiration=now.Add(time.Duration(days)*24*time.Hour)}
 if days==0 {expiration=nil}
 if days==0 {_,_=a.db.Exec("INSERT INTO vip_members(user_id,expires_at) VALUES(?,NULL) ON CONFLICT(user_id) DO UPDATE SET expires_at=NULL",userID)} else {
  _,_=a.db.Exec("INSERT INTO vip_members(user_id,expires_at) VALUES(?,?) ON CONFLICT(user_id) DO UPDATE SET expires_at=excluded.expires_at",userID,expiration)
 }
 if a.cfg.VIPRoleID!=""&&a.cfg.GuildID!="" {_=a.session.GuildMemberRoleAdd(a.cfg.GuildID,userID,a.cfg.VIPRoleID)}
}
func (a *App) expiryWorker(ctx context.Context) {
 ticker:=time.NewTicker(time.Minute);defer ticker.Stop()
 for {select{case <-ctx.Done():return;case <-ticker.C:
  rows,err:=a.db.Query("SELECT user_id FROM vip_members WHERE expires_at IS NOT NULL AND expires_at<=CURRENT_TIMESTAMP");if err!=nil{continue}
  var users []string;for rows.Next(){var u string;if rows.Scan(&u)==nil{users=append(users,u)}};rows.Close()
  for _,u:=range users {if a.cfg.VIPRoleID!=""&&a.cfg.GuildID!=""{_ = a.session.GuildMemberRoleRemove(a.cfg.GuildID,u,a.cfg.VIPRoleID)};_,_=a.db.Exec("DELETE FROM vip_members WHERE user_id=?",u)}
 }}
}
func ensureDataDir(path string) error {return os.MkdirAll(filepath.Dir(path),0755)}
