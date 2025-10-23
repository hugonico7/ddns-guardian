package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/hugonico7/ddns-guardian/internal/cloudflare"
	"github.com/hugonico7/ddns-guardian/internal/config"
	"github.com/hugonico7/ddns-guardian/internal/engine"
	"github.com/hugonico7/ddns-guardian/internal/logging"
	"github.com/joho/godotenv"
)

func main() {
	// Load Environment Variables
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env file")
	}
	// Context
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// Load Logger
	logger := logging.New()

	// Load Environment Config
	cfg := config.Load()
	// Load CloudFront Client
	cfclient := cloudflare.NewClient(cfg.APIToken)

	// Load Engine
	e := engine.New(cfg, cfclient, logger)

	err = e.Run(ctx)
	if err != nil {
		fmt.Println(err.Error())
	}
}
