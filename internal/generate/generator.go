package generate

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/slashexx/reflect/internal/parser"
	"github.com/slashexx/reflect/pkg/models"
)

// Result holds the outcome of test generation.
type Result struct {
	TestFiles  int
	TestCases  int
	OutputDir  string
}

// Generate processes a recorded session and produces .rf test files.
func Generate(session *models.Session, outputDir string, dedup bool) (*Result, error) {
	interactions := session.Interactions
	if len(interactions) == 0 {
		return nil, fmt.Errorf("session has no recorded interactions")
	}

	if dedup {
		interactions = Dedup(interactions)
	}

	// Group interactions by path prefix
	groups := groupByPath(interactions)

	result := &Result{OutputDir: outputDir}

	for groupName, ints := range groups {
		suite := &models.TestSuite{
			Name:   fmt.Sprintf("%s Tests", groupName),
			Target: "{{target}}",
		}

		for _, interaction := range ints {
			tc := interactionToTestCase(interaction)
			suite.Tests = append(suite.Tests, tc)
			result.TestCases++
		}

		ts := time.Now().Format("20060102_150405")
		filename := sanitizeFilename(groupName) + "_" + ts + ".rf"
		outPath := filepath.Join(outputDir, filename)
		if err := parser.WriteTestFile(outPath, suite); err != nil {
			return nil, fmt.Errorf("writing test file %s: %w", filename, err)
		}
		result.TestFiles++
	}

	return result, nil
}

// interactionToTestCase converts a recorded Interaction into a TestCase.
func interactionToTestCase(i models.Interaction) models.TestCase {
	tc := models.TestCase{
		Name: fmt.Sprintf("%s %s", i.Request.Method, i.Request.Path),
		Request: models.TestRequest{
			Method:  i.Request.Method,
			Path:    i.Request.Path,
			Headers: filterHeaders(i.Request.Headers),
			Body:    i.Request.Body,
		},
		Response: models.TestResponse{
			StatusCode: i.Response.StatusCode,
			Headers:    i.Response.Headers,
			Body:       i.Response.Body,
		},
		Expect: models.Expectation{
			Status:  i.Response.StatusCode,
			Headers: filterAssertHeaders(i.Response.Headers),
		},
	}

	// If response body is JSON, set it as exact body match
	body := strings.TrimSpace(i.Response.Body)
	if isJSON(body) {
		tc.Expect.BodyExact = body
	}

	return tc
}

// groupByPath groups interactions by their first path segment.
func groupByPath(interactions []models.Interaction) map[string][]models.Interaction {
	groups := make(map[string][]models.Interaction)
	for _, i := range interactions {
		parts := strings.Split(strings.Trim(i.Request.Path, "/"), "/")
		group := "root"
		if len(parts) > 0 && parts[0] != "" {
			group = parts[0]
		}
		groups[group] = append(groups[group], i)
	}
	return groups
}

// filterHeaders removes noisy request headers that shouldn't be in tests.
func filterHeaders(h map[string]string) map[string]string {
	skip := map[string]bool{
		"Host": true, "User-Agent": true, "Accept-Encoding": true,
		"Connection": true, "Content-Length": true,
	}
	out := make(map[string]string)
	for k, v := range h {
		if !skip[k] {
			out[k] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// filterAssertHeaders picks headers worth asserting on.
func filterAssertHeaders(h map[string]string) map[string]string {
	keep := map[string]bool{"Content-Type": true}
	out := make(map[string]string)
	for k, v := range h {
		if keep[k] {
			out[k] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func isJSON(s string) bool {
	return (strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}")) ||
		(strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]"))
}

func sanitizeFilename(s string) string {
	s = strings.ToLower(s)
	replacer := strings.NewReplacer("/", "-", " ", "-", ".", "-")
	return replacer.Replace(s)
}
