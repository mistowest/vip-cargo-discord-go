package main

import (
 "context"
 "database/sql"
 "log"
 "os"
 "os/signal"
 "syscall"
 "time"
 "github.com/bwmarrin/discordgo"
 _ "modernc.org/sqlite"
)
type App struct {session *discordgo.Session;db *sql.DB;cfg Config}
func main() {
 cfg:=LoadConfig()
 if cfg.DiscordToken==""{log.Fatal("DISCORD_TOKEN não configurado")}
 if err:=ensureDataDir(cfg.DatabasePath);err!=nil{log.Fatal(err)}
 if cfg.MercadoPagoToken==""{log.Println("Aviso: MP_ACCESS_TOKEN não configurado; compras desabilitadas.")}
 db,err:=sql.Open("sqlite",cfg.DatabasePath);if err!=nil{log.Fatal(err)};defer db.Close()
 if err:=initDB(db);err!=nil{log.Fatal(err)}
 session,err:=discordgo.New("Bot "+cfg.DiscordToken);if err!=nil{log.Fatal(err)}
 app:=&App{session:session,db:db,cfg:cfg}
 session.AddHandler(app.onInteraction);session.Identify.Intents=discordgo.IntentsGuilds
 if err:=session.Open();err!=nil{log.Fatal(err)};defer session.Close()
 if err:=app.registerCommands();err!=nil{log.Fatal(err)}
 log.Println("Bot VIP conectado.")
 ctx,cancel:=context.WithCancel(context.Background())
 go app.expiryWorker(ctx)
 if cfg.MercadoPagoToken!=""{go app.paymentWorker(ctx)}
 stop:=make(chan os.Signal,1);signal.Notify(stop,syscall.SIGINT,syscall.SIGTERM);<-stop;cancel();time.Sleep(150*time.Millisecond)
}
