package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPAddr      string
	PublicBaseURL string
	DatabaseURL   string
	UploadDir     string
	AdminEmail    string
	SessionSecret string
	SessionTTL    time.Duration
	MagicLinkTTL  time.Duration
	InvitationTTL time.Duration

	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPass     string
	SMTPFrom     string
	SMTPFromName string
	// SMTPTLS: "starttls" (default), "tls" (implicit, port 465) or "none".
	SMTPTLS string

	// NotifyEmail receives access requests and contact messages (defaults to AdminEmail).
	NotifyEmail string

	RateLimitAuthPerMin   int
	RateLimitFormsPerHour int
	RateLimitLeadsPerHour int
	APIMaxBodyBytes       int64
	MaxUploadBytes        int64
	MaxCSVImportRows      int
	TrustedProxies        []*net.IPNet
	FrameAncestorsEmbed   string
	ServeLegacyStatic     bool
	LegacyRoot            string
	LegacyStaticRoot      string
	WebDist               string
	MigrationsDir         string

	LegalCompany  string
	LegalAddress  string
	LegalEmail    string
	LegalPhone    string
	LegalRegistry string
	LegalDirector string
	LegalHost     string

	ApplePassTypeID      string
	AppleTeamID          string
	ApplePassCertPath    string
	ApplePassKeyPath     string
	ApplePassKeyPassword string
	AppleWWDRCertPath    string

	GoogleWalletIssuerID  string
	GoogleWalletSAKeyPath string
}

func Load() (Config, error) {
	c := Config{
		HTTPAddr:      env("HTTP_ADDR", ":8080"),
		PublicBaseURL: strings.TrimRight(env("PUBLIC_BASE_URL", "http://localhost:8080"), "/"),
		DatabaseURL:   env("DATABASE_URL", ""),
		UploadDir:     env("UPLOAD_DIR", "./uploads"),
		AdminEmail:    strings.ToLower(strings.TrimSpace(env("ADMIN_EMAIL", ""))),
		SessionSecret: env("SESSION_SECRET", ""),
		SessionTTL:    envDuration("SESSION_TTL", 14*24*time.Hour),
		MagicLinkTTL:  envDuration("MAGIC_LINK_TTL", 15*time.Minute),
		InvitationTTL: envDuration("INVITATION_TTL", 7*24*time.Hour),

		SMTPHost:     env("SMTP_HOST", ""),
		SMTPPort:     envInt("SMTP_PORT", 587),
		SMTPUser:     env("SMTP_USER", ""),
		SMTPPass:     env("SMTP_PASSWORD", ""),
		SMTPFrom:     env("SMTP_FROM", ""),
		SMTPFromName: env("SMTP_FROM_NAME", "WebCard"),
		SMTPTLS:      strings.ToLower(env("SMTP_TLS", "starttls")),

		NotifyEmail: strings.ToLower(strings.TrimSpace(env("NOTIFY_EMAIL", ""))),

		RateLimitAuthPerMin:   envInt("RATE_LIMIT_AUTH_PER_MIN", 5),
		RateLimitFormsPerHour: envInt("RATE_LIMIT_FORMS_PER_HOUR", 5),
		RateLimitLeadsPerHour: envInt("RATE_LIMIT_LEADS_PER_HOUR", 10),
		APIMaxBodyBytes:       int64(envInt("API_MAX_BODY_BYTES", 1<<20)),
		MaxUploadBytes:        int64(envInt("MAX_UPLOAD_BYTES", 5<<20)),
		MaxCSVImportRows:      envInt("MAX_CSV_IMPORT_ROWS", 500),
		FrameAncestorsEmbed:   env("FRAME_ANCESTORS_EMBED", "*"),
		ServeLegacyStatic:     envBool("SERVE_LEGACY_DEMO", false),
		LegacyRoot:            env("LEGACY_ROOT", "./legacy"),
		LegacyStaticRoot:      env("LEGACY_STATIC_ROOT", "./legacy-static"),
		WebDist:               env("WEB_DIST", "./frontend/dist"),
		MigrationsDir:         env("MIGRATIONS_DIR", "./migrations"),

		LegalCompany:  env("LEGAL_COMPANY", "Genevois Informatique"),
		LegalAddress:  env("LEGAL_ADDRESS", ""),
		LegalEmail:    env("LEGAL_EMAIL", ""),
		LegalPhone:    env("LEGAL_PHONE", ""),
		LegalRegistry: env("LEGAL_REGISTRY", ""),
		LegalDirector: env("LEGAL_DIRECTOR", ""),
		LegalHost:     env("LEGAL_HOST", ""),

		ApplePassTypeID:      env("APPLE_PASS_TYPE_ID", ""),
		AppleTeamID:          env("APPLE_TEAM_ID", ""),
		ApplePassCertPath:    env("APPLE_PASS_CERT_PATH", ""),
		ApplePassKeyPath:     env("APPLE_PASS_KEY_PATH", ""),
		ApplePassKeyPassword: env("APPLE_PASS_KEY_PASSWORD", ""),
		AppleWWDRCertPath:    env("APPLE_WWDR_CERT_PATH", ""),

		GoogleWalletIssuerID:  env("GOOGLE_WALLET_ISSUER_ID", ""),
		GoogleWalletSAKeyPath: env("GOOGLE_WALLET_SA_KEY_PATH", ""),
	}
	if c.NotifyEmail == "" {
		c.NotifyEmail = c.AdminEmail
	}
	proxies, err := ParseTrustedProxies(env("TRUSTED_PROXIES", ""))
	if err != nil {
		return c, err
	}
	c.TrustedProxies = proxies
	if c.DatabaseURL == "" {
		return c, fmt.Errorf("DATABASE_URL est requis")
	}
	if c.SessionSecret == "" {
		return c, fmt.Errorf("SESSION_SECRET est requis")
	}
	if len(c.SessionSecret) < 32 {
		return c, fmt.Errorf("SESSION_SECRET doit faire au moins 32 caractères")
	}
	if u, err := url.Parse(c.PublicBaseURL); err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return c, fmt.Errorf("PUBLIC_BASE_URL invalide")
	}
	switch c.SMTPTLS {
	case "starttls", "tls", "none":
	default:
		return c, fmt.Errorf("SMTP_TLS doit valoir starttls, tls ou none")
	}
	return c, nil
}

// ParseTrustedProxies accepts a comma separated list of CIDRs or single IPs.
func ParseTrustedProxies(s string) ([]*net.IPNet, error) {
	var out []*net.IPNet
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if !strings.Contains(p, "/") {
			ip := net.ParseIP(p)
			if ip == nil {
				return nil, fmt.Errorf("TRUSTED_PROXIES: adresse invalide %q", p)
			}
			bits := 128
			if ip.To4() != nil {
				ip = ip.To4()
				bits = 32
			}
			out = append(out, &net.IPNet{IP: ip, Mask: net.CIDRMask(bits, bits)})
			continue
		}
		_, n, err := net.ParseCIDR(p)
		if err != nil {
			return nil, fmt.Errorf("TRUSTED_PROXIES: CIDR invalide %q", p)
		}
		out = append(out, n)
	}
	return out, nil
}

func (c Config) PublicHost() string {
	u, err := url.Parse(c.PublicBaseURL)
	if err != nil {
		return ""
	}
	return u.Host
}

func (c Config) SMTPConfigured() bool {
	return c.SMTPHost != "" && c.SMTPFrom != ""
}

func (c Config) AppleWalletEnabled() bool {
	if c.ApplePassTypeID == "" || c.AppleTeamID == "" || c.ApplePassCertPath == "" || c.ApplePassKeyPath == "" || c.AppleWWDRCertPath == "" {
		return false
	}
	for _, p := range []string{c.ApplePassCertPath, c.ApplePassKeyPath, c.AppleWWDRCertPath} {
		if _, err := os.Stat(p); err != nil {
			return false
		}
	}
	return true
}

func (c Config) GoogleWalletEnabled() bool {
	if c.GoogleWalletIssuerID == "" || c.GoogleWalletSAKeyPath == "" {
		return false
	}
	_, err := os.Stat(c.GoogleWalletSAKeyPath)
	return err == nil
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil {
			return n
		}
	}
	return def
}

func envBool(key string, def bool) bool {
	if v := os.Getenv(key); v != "" {
		switch strings.ToLower(v) {
		case "1", "true", "yes", "on":
			return true
		case "0", "false", "no", "off":
			return false
		}
	}
	return def
}

func envDuration(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		d, err := time.ParseDuration(v)
		if err == nil {
			return d
		}
	}
	return def
}
