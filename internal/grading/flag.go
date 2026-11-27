package grading

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// GenerateDynamicFlag derives a deterministic per-user, per-instance HMAC-SHA256 flag.
func GenerateDynamicFlag(secret, prefix, userID, unitSlug, instanceID string) string {
	if prefix == "" {
		prefix = "FLAG{"
	}
	mac := hmac.New(sha256.New, []byte(secret))
	fmt.Fprintf(mac, "%s:%s:%s", userID, unitSlug, instanceID)
	tag := hex.EncodeToString(mac.Sum(nil))[:16]
	cleanSlug := strings.ReplaceAll(unitSlug, "-", "_")
	return fmt.Sprintf("%s%s_%s}", prefix, cleanSlug, tag)
}

// VerifyDynamicFlag verifies a submitted flag in constant time.
func VerifyDynamicFlag(secret, prefix, userID, unitSlug, instanceID, submitted string) bool {
	expected := GenerateDynamicFlag(secret, prefix, userID, unitSlug, instanceID)
	return hmac.Equal([]byte(strings.TrimSpace(submitted)), []byte(expected))
}
