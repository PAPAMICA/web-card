package webhook

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var errSSRF = errors.New("URL webhook interdite (https public uniquement)")

var forbiddenNets []*net.IPNet

func init() {
	for _, c := range []string{
		"0.0.0.0/8", "10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8", "169.254.0.0/16", "172.16.0.0/12",
		"192.0.0.0/24", "192.0.2.0/24", "192.88.99.0/24", "192.168.0.0/16", "198.18.0.0/15",
		"198.51.100.0/24", "203.0.113.0/24", "224.0.0.0/4", "240.0.0.0/4", "255.255.255.255/32",
		"::/128", "::1/128", "64:ff9b::/96", "64:ff9b:1::/48", "100::/64", "2001::/32", "2001:db8::/32",
		"2002::/16", "fc00::/7", "fe80::/10", "ff00::/8",
	} {
		_, n, err := net.ParseCIDR(c)
		if err == nil {
			forbiddenNets = append(forbiddenNets, n)
		}
	}
}

func ipForbidden(ip net.IP) bool {
	if ip == nil || ip.IsUnspecified() || ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsInterfaceLocalMulticast() {
		return true
	}
	if v4 := ip.To4(); v4 != nil {
		ip = v4
	}
	for _, n := range forbiddenNets {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

// Resolver is replaceable in tests.
var Resolver = func(host string) ([]net.IP, error) { return net.LookupIP(host) }

func resolveWebhookHost(host string) ([]net.IP, error) {
	if ip := net.ParseIP(host); ip != nil {
		if ipForbidden(ip) {
			return nil, errSSRF
		}
		return []net.IP{ip}, nil
	}
	if strings.EqualFold(host, "localhost") || strings.HasSuffix(strings.ToLower(host), ".localhost") ||
		strings.HasSuffix(strings.ToLower(host), ".internal") || strings.HasSuffix(strings.ToLower(host), ".local") {
		return nil, errSSRF
	}
	ips, err := Resolver(host)
	if err != nil || len(ips) == 0 {
		return nil, errSSRF
	}
	for _, ip := range ips {
		if ipForbidden(ip) {
			return nil, errSSRF
		}
	}
	return ips, nil
}

func ValidateWebhookURL(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || len(raw) > 500 {
		return nil, errSSRF
	}
	if p := u.Port(); p != "" && p != "443" && p != "8443" {
		return nil, errSSRF
	}
	if _, err := resolveWebhookHost(u.Hostname()); err != nil {
		return nil, err
	}
	return u, nil
}

type pinnedDialer struct {
	host string
	ips  []net.IP
}

func (d *pinnedDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil || host != d.host {
		return nil, errSSRF
	}
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	var lastErr error = errSSRF
	for _, ip := range d.ips {
		if ipForbidden(ip) {
			return nil, errSSRF
		}
		conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
		lastErr = err
	}
	return nil, lastErr
}

// Result describes one delivery attempt.
type Result struct {
	StatusCode int
	Duration   time.Duration
	Err        error
}

// Post delivers a signed event. DNS is resolved once, checked, and pinned for the
// connection (no DNS rebinding); redirects and proxies are disabled.
func Post(targetURL, secret, event string, payload interface{}) Result {
	start := time.Now()
	res := func(code int, err error) Result {
		return Result{StatusCode: code, Duration: time.Since(start), Err: err}
	}
	u, err := url.Parse(strings.TrimSpace(targetURL))
	if err != nil || u.Scheme != "https" || u.User != nil {
		return res(0, errSSRF)
	}
	if _, err := ValidateWebhookURL(targetURL); err != nil {
		return res(0, err)
	}
	ips, err := resolveWebhookHost(u.Hostname())
	if err != nil {
		return res(0, err)
	}
	deliveryID := randomID()
	ts := time.Now().UTC()
	body, err := json.Marshal(map[string]interface{}{
		"id": deliveryID, "event": event, "payload": payload, "timestamp": ts.Format(time.RFC3339),
	})
	if err != nil {
		return res(0, err)
	}
	transport := &http.Transport{
		Proxy:                 nil,
		TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12},
		DialContext:           (&pinnedDialer{host: u.Hostname(), ips: ips}).DialContext,
		ResponseHeaderTimeout: 10 * time.Second,
		MaxIdleConns:          1,
		DisableKeepAlives:     true,
	}
	client := &http.Client{
		Timeout:   15 * time.Second,
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return fmt.Errorf("redirection interdite")
		},
	}
	req, err := http.NewRequest(http.MethodPost, u.String(), bytes.NewReader(body))
	if err != nil {
		return res(0, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "WebCard-Webhook/1.0")
	req.Header.Set("X-WebCard-Event", event)
	req.Header.Set("X-WebCard-Delivery", deliveryID)
	stamp := fmt.Sprint(ts.Unix())
	req.Header.Set("X-WebCard-Timestamp", stamp)
	req.Header.Set("X-WebCard-Signature", "sha256="+Sign(stamp, body, secret))
	resp, err := client.Do(req)
	if err != nil {
		return res(0, err)
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	_ = resp.Body.Close()
	if resp.StatusCode >= 300 {
		return res(resp.StatusCode, fmt.Errorf("réponse HTTP %d", resp.StatusCode))
	}
	return res(resp.StatusCode, nil)
}

func randomID() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
