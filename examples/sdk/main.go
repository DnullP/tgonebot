package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/DnullP/tgonebot"
	"github.com/DnullP/tgonebot/config"
)

func main() {
	cfg, err := config.LoadConfig("config.json")
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}

	service, err := tgonebot.New(*cfg, tgonebot.Options{
		TelegramToken: os.Getenv("TG_ONEBOT_TELEGRAM_TOKEN"),
		ServiceName:   "my-app-bundled-tg-onebot",
	})
	if err != nil {
		log.Fatalf("create service failed: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := service.Run(ctx); err != nil {
		log.Fatalf("service run failed: %v", err)
	}
}
