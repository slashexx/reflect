package replay

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/slashexx/reflect/pkg/models"
)

// Assert validates an HTTP response against expectations.
func Assert(expect models.Expectation, statusCode int, headers map[string]string, body string) []models.AssertionResult {
	var results []models.AssertionResult

	// Assert status code
	results = append(results, models.AssertionResult{
		Type:     "status",
		Path:     "status_code",
		Expected: fmt.Sprintf("%d", expect.Status),
		Actual:   fmt.Sprintf("%d", statusCode),
		Passed:   statusCode == expect.Status,
	})

	// Assert headers
	for k, v := range expect.Headers {
		actual, ok := headers[k]
		passed := ok && strings.EqualFold(actual, v)
		results = append(results, models.AssertionResult{
			Type:     "header",
			Path:     k,
			Expected: v,
			Actual:   actual,
			Passed:   passed,
		})
	}

	// Assert exact body match
	if expect.BodyExact != "" {
		passed := jsonEqual(expect.BodyExact, body)
		results = append(results, models.AssertionResult{
			Type:     "body_exact",
			Path:     "body",
			Expected: truncateForDisplay(expect.BodyExact, 200),
			Actual:   truncateForDisplay(body, 200),
			Passed:   passed,
		})
	}

	// Assert body fields
	for _, fa := range expect.BodyFields {
		result := assertField(fa, body)
		results = append(results, result)
	}

	return results
}

// assertField checks a single field assertion against the body.
func assertField(fa models.FieldAssertion, body string) models.AssertionResult {
	actual, err := extractJSONPath(body, fa.Path)
	if err != nil {
		return models.AssertionResult{
			Type:     "body_field",
			Path:     fa.Path,
			Expected: fmt.Sprintf("%v", fa.Value),
			Actual:   fmt.Sprintf("error: %s", err),
			Passed:   false,
		}
	}

	var passed bool
	switch fa.Operator {
	case "eq", "":
		passed = fmt.Sprintf("%v", actual) == fmt.Sprintf("%v", fa.Value)
	case "contains":
		passed = strings.Contains(fmt.Sprintf("%v", actual), fmt.Sprintf("%v", fa.Value))
	case "regex":
		re, err := regexp.Compile(fmt.Sprintf("%v", fa.Value))
		if err == nil {
			passed = re.MatchString(fmt.Sprintf("%v", actual))
		}
	case "exists":
		passed = actual != nil
	}

	return models.AssertionResult{
		Type:     "body_field",
		Path:     fa.Path,
		Expected: fmt.Sprintf("%v", fa.Value),
		Actual:   fmt.Sprintf("%v", actual),
		Passed:   passed,
	}
}

// extractJSONPath does simple dot-notation path extraction from JSON.
func extractJSONPath(body string, path string) (any, error) {
	var data any
	if err := json.Unmarshal([]byte(body), &data); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}

	parts := strings.Split(path, ".")
	current := data
	for _, part := range parts {
		switch v := current.(type) {
		case map[string]any:
			var ok bool
			current, ok = v[part]
			if !ok {
				return nil, fmt.Errorf("field %q not found", part)
			}
		default:
			return nil, fmt.Errorf("cannot traverse into %T at %q", current, part)
		}
	}

	return current, nil
}

// timestampRe matches ISO 8601 dates and timestamps.
var timestampRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}(T\d{2}:\d{2}:\d{2}.*)?$`)

// jsonEqual compares two JSON strings for structural equality,
// ignoring any string values that look like dates or timestamps.
func jsonEqual(a, b string) bool {
	var va, vb any
	if err := json.Unmarshal([]byte(a), &va); err != nil {
		return a == b
	}
	if err := json.Unmarshal([]byte(b), &vb); err != nil {
		return a == b
	}

	stripTimestamps(va)
	stripTimestamps(vb)

	ja, _ := json.Marshal(va)
	jb, _ := json.Marshal(vb)
	return string(ja) == string(jb)
}

// stripTimestamps recursively replaces timestamp-like string values
// with a sentinel so they don't affect comparison.
func stripTimestamps(v any) {
	switch val := v.(type) {
	case map[string]any:
		for k, child := range val {
			if s, ok := child.(string); ok && timestampRe.MatchString(s) {
				val[k] = "<<timestamp>>"
			} else {
				stripTimestamps(child)
			}
		}
	case []any:
		for i, child := range val {
			if s, ok := child.(string); ok && timestampRe.MatchString(s) {
				val[i] = "<<timestamp>>"
			} else {
				stripTimestamps(child)
			}
		}
	}
}

func truncateForDisplay(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
