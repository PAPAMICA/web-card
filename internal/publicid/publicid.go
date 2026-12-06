package publicid

import (
	"regexp"
	"strings"

	"github.com/google/uuid"
)

var legacyK = regexp.MustCompile(`(?i)^[0-9a-fk]{8,9}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-fk]{4}-[0-9a-fk]{12,13}$`)

// Valid reports whether id is a routable public card identifier.
func Valid(id string) bool {
	id = strings.TrimSpace(id)
	if id == "" {
		return false
	}
	if id == "template" {
		return true
	}
	if _, err := uuid.Parse(id); err == nil {
		return true
	}
	if len(id) == 37 && strings.Contains(strings.ToLower(id), "k") && legacyK.MatchString(id) {
		return true
	}
	return false
}

// LooksLegacyNonUUID is true for production 37-char folder names with 'k'.
func LooksLegacyNonUUID(id string) bool {
	return len(id) == 37 && strings.Contains(strings.ToLower(id), "k") && legacyK.MatchString(id)
}
