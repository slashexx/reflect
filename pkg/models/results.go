package models

import "time"

// TestResult is the outcome of executing a single test case.
type TestResult struct {
	TestName   string            `json:"test_name"`
	Passed     bool              `json:"passed"`
	DurationMs int64             `json:"duration_ms"`
	Assertions []AssertionResult `json:"assertions"`
	Error      string            `json:"error,omitempty"`
}

// AssertionResult is the outcome of a single assertion within a test.
type AssertionResult struct {
	Type     string `json:"type"`     // "status", "header", "body_exact", "body_field"
	Path     string `json:"path"`     // what was checked
	Expected string `json:"expected"`
	Actual   string `json:"actual"`
	Passed   bool   `json:"passed"`
}

// ReplayReport is the full result of a replay run.
type ReplayReport struct {
	SessionName string       `json:"session_name"`
	Target      string       `json:"target"`
	StartedAt   time.Time    `json:"started_at"`
	EndedAt     time.Time    `json:"ended_at"`
	Total       int          `json:"total"`
	Passed      int          `json:"passed"`
	Failed      int          `json:"failed"`
	DurationMs  int64        `json:"duration_ms"`
	Results     []TestResult `json:"results"`
}
