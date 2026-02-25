package replay

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/slashexx/reflect/pkg/models"
)

// Engine executes test suites and reports results.
type Engine struct {
	Target  string
	Client  *http.Client
	Results chan models.TestResult // stream results to TUI
}

// NewEngine creates a new replay engine.
func NewEngine(target string) *Engine {
	return &Engine{
		Target: strings.TrimRight(target, "/"),
		Client: &http.Client{
			Timeout: 30 * time.Second,
		},
		Results: make(chan models.TestResult, 64),
	}
}

// RunSuite executes all tests in a suite.
func (e *Engine) RunSuite(ctx context.Context, suite *models.TestSuite) *models.ReplayReport {
	target := e.Target
	if suite.Target != "" && suite.Target != "{{target}}" {
		target = suite.Target
	}

	report := &models.ReplayReport{
		SessionName: suite.Name,
		Target:      target,
		StartedAt:   time.Now().UTC(),
	}

	for _, tc := range suite.Tests {
		select {
		case <-ctx.Done():
			return report
		default:
		}

		result := e.runTest(ctx, target, tc)
		report.Results = append(report.Results, result)
		report.Total++
		if result.Passed {
			report.Passed++
		} else {
			report.Failed++
		}

		// Stream to TUI
		select {
		case e.Results <- result:
		default:
		}
	}

	report.EndedAt = time.Now().UTC()
	report.DurationMs = report.EndedAt.Sub(report.StartedAt).Milliseconds()

	close(e.Results)
	return report
}

// runTest executes a single test case.
func (e *Engine) runTest(ctx context.Context, target string, tc models.TestCase) models.TestResult {
	start := time.Now()

	result := models.TestResult{
		TestName: tc.Name,
		Passed:   true,
	}

	// Build request
	url := target + tc.Request.Path
	var bodyReader io.Reader
	if tc.Request.Body != "" {
		bodyReader = bytes.NewBufferString(tc.Request.Body)
	}

	req, err := http.NewRequestWithContext(ctx, tc.Request.Method, url, bodyReader)
	if err != nil {
		result.Passed = false
		result.Error = fmt.Sprintf("building request: %s", err)
		result.DurationMs = time.Since(start).Milliseconds()
		return result
	}

	for k, v := range tc.Request.Headers {
		req.Header.Set(k, v)
	}

	// Execute
	resp, err := e.Client.Do(req)
	if err != nil {
		result.Passed = false
		result.Error = fmt.Sprintf("executing request: %s", err)
		result.DurationMs = time.Since(start).Milliseconds()
		return result
	}
	defer resp.Body.Close()

	// Read response
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		result.Passed = false
		result.Error = fmt.Sprintf("reading response: %s", err)
		result.DurationMs = time.Since(start).Milliseconds()
		return result
	}

	// Collect response headers
	respHeaders := make(map[string]string)
	for k, v := range resp.Header {
		respHeaders[k] = strings.Join(v, ", ")
	}

	// Run assertions
	result.Assertions = Assert(tc.Expect, resp.StatusCode, respHeaders, string(bodyBytes))
	for _, a := range result.Assertions {
		if !a.Passed {
			result.Passed = false
			break
		}
	}

	result.DurationMs = time.Since(start).Milliseconds()
	return result
}
