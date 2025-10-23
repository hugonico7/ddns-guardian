// Package config
package config

import (
	"os"
	"time"
)

type Config struct {
	APIToken string
	ZoneID   string
	FQDN     string
	Interval time.Duration
}

func Load() *Config {
	interval, err := time.ParseDuration(os.Getenv("CHECK_INTERVAL"))
	if err != nil {
		interval = 5 * time.Minute
	}
	return &Config{
		APIToken: os.Getenv("CLOUDFLARE_API_TOKEN"),
		ZoneID:   os.Getenv("CLOUDFLARE_ZONE_ID"),
		FQDN:     os.Getenv("FQDN"),
		Interval: interval,
	}
}
