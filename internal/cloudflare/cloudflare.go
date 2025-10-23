// Package cloudflare utilities
package cloudflare

import (
	"context"

	cf "github.com/cloudflare/cloudflare-go/v6"
	"github.com/cloudflare/cloudflare-go/v6/dns"
	"github.com/cloudflare/cloudflare-go/v6/option"
)

type Record struct {
	ID      string
	Name    string
	Content string
	TTL     int
	Proxied bool
}

type Client struct {
	cf *cf.Client
}

type DNSClient interface {
	FindARecord(ctx context.Context, zoneID, fqdn string) (Record, error)
	UpdateRecordContent(ctx context.Context, zoneID, recordID, newIP string) error
}

func NewClient(apiToken string) *Client {
	sdk := cf.NewClient(
		option.WithAPIToken(apiToken),
	)
	return &Client{cf: sdk}
}

func (c *Client) FindARecord(ctx context.Context, zoneID, fqdn string) (*Record, error) {
	var record *dns.RecordResponse

	query := dns.RecordListParams{
		ZoneID: cf.F(zoneID),
	}
	dnsRecords, err := c.cf.DNS.Records.List(ctx, query)
	if err != nil {
		return &Record{}, err
	}
	for i := range dnsRecords.Result {
		r := &dnsRecords.Result[i]
		if r.Name == fqdn && r.Type == "A" {
			record = r
		}
	}
	return &Record{
		ID:      record.ID,
		Name:    record.Name,
		Content: record.Content,
		TTL:     int(record.TTL),
		Proxied: record.Proxied,
	}, nil
}

func (c *Client) UpdateRecordContent(ctx context.Context, zoneID, recordID, fqdn, newIP string) error {
	params := dns.RecordEditParams{
		ZoneID: cf.F(zoneID),
		Body: dns.ARecordParam{
			Content: cf.F(newIP),
			Name:    cf.F(fqdn),
			TTL:     cf.F(dns.TTL(60)),
			Proxied: cf.F(false),
		},
	}
	_, err := c.cf.DNS.Records.Edit(ctx, recordID, params)
	if err != nil {
		return err
	}
	return nil
}
