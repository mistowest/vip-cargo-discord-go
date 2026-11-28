package main

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DiscordToken string
	GuildID string
	AdminRoleID string
	MercadoPagoToken string
	VIPRoleIDs map[string]string
	VIPChannelID string
	DatabasePath string
	PollInterval time.Duration
	PaymentTimeout time.Duration
}

func LoadConfig() Config {
	_ = godotenv.Load()
	return Config{
		DiscordToken: os.Getenv("DISCORD_TOKEN"),
		GuildID: os.Getenv("DISCORD_GUILD_ID"),
		AdminRoleID: os.Getenv("DISCORD_ADMIN_ROLE_ID"),
		MercadoPagoToken: os.Getenv("MP_ACCESS_TOKEN"),
		VIPRoleIDs: map[string]string{\n   "monthly": os.Getenv("VIP_ROLE_MONTHLY_ID"),\n   "quarterly": os.Getenv("VIP_ROLE_QUARTERLY_ID"),\n   "annual": os.Getenv("VIP_ROLE_ANNUAL_ID"),\n   "lifetime": os.Getenv("VIP_ROLE_LIFETIME_ID"),\n  },
		VIPChannelID: os.Getenv("VIP_CHANNEL_ID"),
		DatabasePath: envOr("DATABASE_PATH", "./data/vip.db"),
		PollInterval: durationOr("POLL_INTERVAL", 10*time.Second),
		PaymentTimeout: durationOr("PAYMENT_TIMEOUT", 30*time.Minute),
	}
}
func envOr(k, fallback string) string { if v:=os.Getenv(k); v!="" { return v }; return fallback }
func durationOr(k string, fallback time.Duration) time.Duration { v:=os.Getenv(k); if v=="" { return fallback }; d,e:=time.ParseDuration(v); if e!=nil { return fallback }; return d }
func parseInt(s string, fallback int) int { n,e:=strconv.Atoi(s); if e!=nil { return fallback }; return n }
