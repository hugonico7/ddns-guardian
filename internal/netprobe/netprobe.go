// Package netprobe contiene utilidades de red: IP pública y resolución DNS.
package netprobe

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"
)

// PublicIPv4 Return your Public IPv4
func PublicIPv4(ctx context.Context) (netip.Addr, error) {
	cliente := &http.Client{
		Timeout: 3 * time.Second,
	}

	req, err := http.NewRequestWithContext(ctx, "GET", "https://api.ipify.org?format=text", nil)
	if err != nil {
		return netip.Addr{}, err
	}

	req.Header.Add("User-Agent", "ip-check/0.1")

	response, err := cliente.Do(req)
	if err != nil {
		return netip.Addr{}, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return netip.Addr{}, fmt.Errorf("unexpected status: %s", response.Status)
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return netip.Addr{}, err
	}

	ip := strings.TrimSpace(string(body))

	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return netip.Addr{}, err
	}

	return addr, nil
}

func ResolveA(ctx context.Context, fqdn string) (netip.Addr, error) {
	customResolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			dialer := &net.Dialer{Timeout: 1 * time.Second}
			server := "1.1.1.1:53"
			return dialer.DialContext(ctx, network, server)
		},
	}

	ips, err := customResolver.LookupIPAddr(ctx, fqdn)
	if err != nil {
		fmt.Println("Error al resolver:", err)
		return netip.Addr{}, err
	}
	if len(ips) == 0 {
		return netip.Addr{}, fmt.Errorf("no se encontró IP para %s", fqdn)
	}

	ipResolved, err := netip.ParseAddr(ips[0].IP.String())
	if err != nil {
		return netip.Addr{}, err
	}

	return ipResolved, nil
}
