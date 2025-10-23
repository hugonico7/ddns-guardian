// Package engine
package engine

import (
	"context"
	"log/slog"
	"time"

	"github.com/hugonico7/ddns-guardian/internal/cloudflare"
	"github.com/hugonico7/ddns-guardian/internal/config"
	"github.com/hugonico7/ddns-guardian/internal/netprobe"
)

type Engine struct {
	cfg      *config.Config
	cfClient *cloudflare.Client
	logger   *slog.Logger
}

func New(cfg *config.Config, cfClient *cloudflare.Client, logger *slog.Logger) *Engine {
	return &Engine{
		cfg:      cfg,
		cfClient: cfClient,
		logger:   logger,
	}
}

func (e *Engine) Run(ctx context.Context) error {
	ticker := time.NewTicker(e.cfg.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			e.logger.Info("Starting IP check cycle")

			publicIPv4, err := netprobe.PublicIPv4(ctx)
			if err != nil {
				e.logger.Error("Failed to obtain public IP", "error", err)
				continue
			}

			ipv4Resolved, err := netprobe.ResolveA(ctx, e.cfg.FQDN)
			if err != nil {
				e.logger.Error("Failed to resolve DNS", "fqdn", e.cfg.FQDN, "error", err)
				continue
			}

			if publicIPv4 != ipv4Resolved {
				e.logger.Info("IP address changed, updating DNS",
					"old_ip", ipv4Resolved.String(),
					"new_ip", publicIPv4.String(),
					"fqdn", e.cfg.FQDN)

				record, err := e.cfClient.FindARecord(ctx, e.cfg.ZoneID, e.cfg.FQDN)
				if err != nil {
					e.logger.Error("Failed to find DNS record", "fqdn", e.cfg.FQDN, "error", err)
					continue
				}

				err = e.cfClient.UpdateRecordContent(ctx, e.cfg.ZoneID, record.ID, e.cfg.FQDN, publicIPv4.String())
				if err != nil {
					e.logger.Error("Failed to update DNS record", "record_id", record.ID, "error", err)
					continue
				}

				e.logger.Info("DNS record updated successfully",
					"fqdn", e.cfg.FQDN,
					"new_ip", publicIPv4.String())
			} else {
				e.logger.Info("IP address unchanged", "ip", publicIPv4.String())
			}

		case <-ctx.Done():
			e.logger.Info("Shutting down engine")
			return ctx.Err()
		}
	}
}
