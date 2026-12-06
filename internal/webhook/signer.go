package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"
)

// MaxSkew is the age beyond which receivers should reject a delivery (replay protection).
const MaxSkew = 5 * time.Minute

// Sign returns hex(HMAC-SHA256(secret, timestamp + "." + body)), sent as
// X-WebCard-Signature: sha256=<hex>. timestamp is the X-WebCard-Timestamp header
// value (Unix seconds), so a captured request cannot be replayed with a new timestamp.
func Sign(timestamp string, body []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte{'.'})
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// Verify checks a signature in constant time and rejects timestamps older (or
// further in the future) than MaxSkew. Reference implementation for receivers.
func Verify(timestamp string, body []byte, secret, signature string, now time.Time) bool {
	sec, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return false
	}
	if d := now.Sub(time.Unix(sec, 0)); d > MaxSkew || d < -MaxSkew {
		return false
	}
	return hmac.Equal([]byte(Sign(timestamp, body, secret)), []byte(signature))
}
