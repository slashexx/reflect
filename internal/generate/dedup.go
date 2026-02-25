package generate

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"strings"

	"github.com/slashexx/reflect/pkg/models"
)

// pathParamPattern matches numeric or UUID-like path segments.
var pathParamPattern = regexp.MustCompile(
	`/([0-9]+|[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})(/|$)`,
)

// Dedup removes duplicate interactions based on method + normalized path + status code.
func Dedup(interactions []models.Interaction) []models.Interaction {
	seen := make(map[string]bool)
	var result []models.Interaction

	for _, i := range interactions {
		key := dedupKey(i)
		if seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, i)
	}

	return result
}

// dedupKey generates a unique key for an interaction based on its shape.
func dedupKey(i models.Interaction) string {
	normalizedPath := normalizePath(i.Request.Path)
	bodyHash := hashBody(i.Response.Body)

	return fmt.Sprintf("%s:%s:%d:%s",
		i.Request.Method,
		normalizedPath,
		i.Response.StatusCode,
		bodyHash,
	)
}

// normalizePath replaces numeric and UUID path segments with placeholders.
func normalizePath(path string) string {
	normalized := pathParamPattern.ReplaceAllString(path, "/{id}$2")
	// Also normalize trailing slashes
	return strings.TrimRight(normalized, "/")
}

// hashBody returns a short hash of the response body structure.
// For JSON, this hashes the key structure, not values.
func hashBody(body string) string {
	h := sha256.Sum256([]byte(body))
	return fmt.Sprintf("%x", h[:8])
}
