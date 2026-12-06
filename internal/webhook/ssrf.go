package webhook

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func jsonMarshalPayload(event string, payload interface{}) ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"event": event, "payload": payload, "timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

var errSSRF = errors.New("URL webhook interdite")

var cgnatNet *net.IPNet

func init() {
	_, cgnatNet, _ = net.ParseCIDR("100.64.0.0/10")
}

func ipForbidden(ip net.IP) bool {
	if ip == nil || ip.IsUnspecified() {
		return true
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return true
	}
	if cgnatNet != nil && cgnatNet.Contains(ip) {
		return true
	}
	return false
}

func resolveWebhookHost(host string) ([]net.IP, error) {
	ips, err := net.LookupIP(host)
	if err != nil {
		return nil, errSSRF
	}
	var allowed []net.IP
	for _, ip := range ips {
		if ipForbidden(ip) {
			return nil, errSSRF
		}
		allowed = append(allowed, ip)
	}
	if len(allowed) == 0 {
		return nil, errSSRF
	}
	return allowed, nil
}

func ValidateWebhookURL(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return nil, errSSRF
	}
	if u.User != nil {
		return nil, errSSRF
	}
	if _, err := resolveWebhookHost(u.Hostname()); err != nil {
		return nil, err
	}
	return u, nil
}

type pinnedDialer struct {
	hostIPs map[string][]net.IP
}

func (d *pinnedDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	ips := d.hostIPs[host]
	if len(ips) == 0 {
		return nil, errSSRF
	}
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	var lastErr error
	for _, ip := range ips {
		if ipForbidden(ip) {
			return nil, errSSRF
		}
		addr := net.JoinHostPort(ip.String(), port)
		conn, err := dialer.DialContext(ctx, network, addr)
		if err == nil {
			return conn, nil
		}
		lastErr = err
	}
	if lastErr == nil {
		lastErr = errSSRF
	}
	return nil, lastErr
}

func PostSafe(targetURL, secret, event string, payload interface{}, signer func([]byte, string) string) error {
	u, err := ValidateWebhookURL(targetURL)
	if err != nil {
		return err
	}
	ips, err := resolveWebhookHost(u.Hostname())
	if err != nil {
		return err
	}
	b, err := jsonMarshalPayload(event, payload)
	if err != nil {
		return err
	}
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
		DialContext: (&pinnedDialer{hostIPs: map[string][]net.IP{u.Hostname(): ips}}).DialContext,
	}
	client := &http.Client{
		Timeout:   10 * time.Second,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return fmt.Errorf("redirection interdite")
		},
	}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, targetURL, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-WebCard-Signature", "sha256="+signer(b, secret))
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	return nil
}