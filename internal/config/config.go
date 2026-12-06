package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPAddr            string
	PublicBaseURL       string
	DatabaseURL         string
	UploadDir           string
	AdminEmail          string
	SessionSecret       string
	SessionTTL          time.Duration
	MagicLinkTTL        time.Duration
	SMTPHost            string
	SMTPPort            int
	SMTPUser            string
	SMTPPass            string
	SMTPFrom            string
	SMTPFromName        string
	RateLimitAuthPerMin int
	APIMaxBodyBytes     int64
	TrustedProxies      []string
	FrameAncestorsEmbed string
	ServeLegacyStatic   bool
	LegacyRoot          string
	LegacyStaticRoot    string

	ApplePassTypeID      string
	AppleTeamID          string
	ApplePassCertPath    string
	ApplePassKeyPath     string
	ApplePassKeyPassword string
	AppleWWDRCertPath    string

	GoogleWalletIssuerID   string
	GoogleWalletSAKeyPath  string
}

func Load() (Config, error) {
	c := Config{
		HTTPAddr:            env("HTTP_ADDR", ":8080"),
		PublicBaseURL:       strings.TrimRight(env("PUBLIC_BASE_URL", "http://localhost:8080"), "/"),
		DatabaseURL:         env("DATABASE_URL", ""),
		UploadDir:           env("UPLOAD_DIR", "./uploads"),
		AdminEmail:          strings.ToLower(strings.TrimSpace(env("ADMIN_EMAIL", ""))),
		SessionSecret:       env("SESSION_SECRET", ""),
		SessionTTL:          envDuration("SESSION_TTL", 14*24*time.Hour),
		MagicLinkTTL:        envDuration("MAGIC_LINK_TTL", 15*time.Minute),
		SMTPHost:            env("SMTP_HOST", ""),
		SMTPPort:            envInt("SMTP_PORT", 587),
		SMTPUser:            env("SMTP_USER", ""),
		SMTPPass:            env("SMTP_PASSWORD", ""),
		SMTPFrom:            env("SMTP_FROM", ""),
		SMTPFromName:        env("SMTP_FROM_NAME", "WebCard"),
		RateLimitAuthPerMin: envInt("RATE_LIMIT_AUTH_PER_MIN", 5),
		APIMaxBodyBytes:     int64(envInt("API_MAX_BODY_BYTES", 1<<20)),
		TrustedProxies:      splitCSV(env("TRUSTED_PROXIES", "")),
		FrameAncestorsEmbed: env("FRAME_ANCESTORS_EMBED", "*"),
		ServeLegacyStatic:   envBool("SERVE_LEGACY_DEMO", true),
		LegacyRoot:          env("LEGACY_ROOT", "./legacy"),
		LegacyStaticRoot:    env("LEGACY_STATIC_ROOT", "./legacy-static"),

		ApplePassTypeID:      env("APPLE_PASS_TYPE_ID", ""),
		AppleTeamID:          env("APPLE_TEAM_ID", ""),
		ApplePassCertPath:    env("APPLE_PASS_CERT_PATH", ""),
		ApplePassKeyPath:     env("APPLE_PASS_KEY_PATH", ""),
		ApplePassKeyPassword: env("APPLE_PASS_KEY_PASSWORD", ""),
		AppleWWDRCertPath:    env("APPLE_WWDR_CERT_PATH", ""),

		GoogleWalletIssuerID:  env("GOOGLE_WALLET_ISSUER_ID", ""),
		GoogleWalletSAKeyPath: env("GOOGLE_WALLET_SA_KEY_PATH", ""),
	}
	if c.DatabaseURL == "" {
		return c, fmt.Errorf("DATABASE_URL est requis")
	}
	if c.SessionSecret == "" {
		return c, fmt.Errorf("SESSION_SECRET est requis")
	}
	if len(c.SessionSecret) < 32 {
		return c, fmt.Errorf("SESSION_SECRET doit faire au moins 32 caractères")
	}
	return c, nil
}

func (c Config) AppleWalletEnabled() bool {
	return c.ApplePassTypeID != "" && c.AppleTeamID != "" &&
		c.ApplePassCertPath != "" && c.ApplePassKeyPath != "" && c.AppleWWDRCertPath != ""
}

func (c Config) GoogleWalletEnabled() bool {
	return c.GoogleWalletIssuerID != "" && c.GoogleWalletSAKeyPath != ""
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

func splitCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	var out []string
	for _, p := range strings.Split(s, ",") {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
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