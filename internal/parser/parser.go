package parser

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/slashexx/reflect/pkg/models"
)

// state tracks where we are in the .rf file.
type state int

const (
	stateRoot    state = iota // outside everything
	stateSuite               // inside suite { }
	stateTest                // inside test { }
	stateRequest             // inside request { }
	stateExpect              // inside expect { }
	stateReqBody             // inside request > body { }
	stateExpBody             // inside expect > body { }
)

// ParseTestFile parses an .rf test file into a TestSuite.
func ParseTestFile(path string) (*models.TestSuite, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening test file: %w", err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	suite := &models.TestSuite{}
	var currentTest *models.TestCase
	var bodyLines []string
	st := stateRoot

	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		// Skip empty lines and comments
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		switch st {
		case stateRoot:
			if strings.HasPrefix(trimmed, "suite ") {
				suite.Name = extractQuoted(trimmed)
				if strings.HasSuffix(trimmed, "{") {
					st = stateSuite
				}
			}

		case stateSuite:
			if strings.HasPrefix(trimmed, "target ") {
				suite.Target = extractQuoted(trimmed)
			} else if strings.HasPrefix(trimmed, "test ") {
				currentTest = &models.TestCase{Name: extractQuoted(trimmed)}
				if strings.HasSuffix(trimmed, "{") {
					st = stateTest
				}
			} else if trimmed == "}" {
				st = stateRoot
			}

		case stateTest:
			if trimmed == "request {" {
				st = stateRequest
			} else if trimmed == "expect {" {
				st = stateExpect
			} else if trimmed == "}" {
				if currentTest != nil {
					suite.Tests = append(suite.Tests, *currentTest)
					currentTest = nil
				}
				st = stateSuite
			}

		case stateRequest:
			if trimmed == "body {" {
				bodyLines = nil
				st = stateReqBody
			} else if trimmed == "}" {
				st = stateTest
			} else if currentTest != nil {
				parseRequestLine(trimmed, currentTest)
			}

		case stateExpect:
			if trimmed == "body {" {
				bodyLines = nil
				st = stateExpBody
			} else if trimmed == "}" {
				st = stateTest
			} else if currentTest != nil {
				parseExpectLine(trimmed, currentTest)
			}

		case stateReqBody:
			if trimmed == "}" {
				if currentTest != nil {
					currentTest.Request.Body = strings.TrimSpace(strings.Join(bodyLines, "\n"))
				}
				st = stateRequest
			} else {
				bodyLines = append(bodyLines, trimmed)
			}

		case stateExpBody:
			if trimmed == "}" {
				if currentTest != nil {
					currentTest.Expect.BodyExact = strings.TrimSpace(strings.Join(bodyLines, "\n"))
				}
				st = stateExpect
			} else {
				bodyLines = append(bodyLines, trimmed)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanning file: %w", err)
	}

	return suite, nil
}

func parseRequestLine(line string, tc *models.TestCase) {
	// HTTP method line: GET /api/users/1
	methods := []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}
	for _, m := range methods {
		if strings.HasPrefix(line, m+" ") {
			tc.Request.Method = m
			tc.Request.Path = strings.TrimPrefix(line, m+" ")
			return
		}
	}

	// Header line: header Key: Value
	if strings.HasPrefix(line, "header ") {
		kv := strings.TrimPrefix(line, "header ")
		if idx := strings.Index(kv, ": "); idx != -1 {
			if tc.Request.Headers == nil {
				tc.Request.Headers = make(map[string]string)
			}
			tc.Request.Headers[kv[:idx]] = kv[idx+2:]
		}
	}
}

func parseExpectLine(line string, tc *models.TestCase) {
	// Status line: status 200
	if strings.HasPrefix(line, "status ") {
		codeStr := strings.TrimPrefix(line, "status ")
		if code, err := strconv.Atoi(codeStr); err == nil {
			tc.Expect.Status = code
		}
		return
	}

	// Header line: header Key: Value
	if strings.HasPrefix(line, "header ") {
		kv := strings.TrimPrefix(line, "header ")
		if idx := strings.Index(kv, ": "); idx != -1 {
			if tc.Expect.Headers == nil {
				tc.Expect.Headers = make(map[string]string)
			}
			tc.Expect.Headers[kv[:idx]] = kv[idx+2:]
		}
		return
	}

	// Field assertion: body.field = value
	if strings.HasPrefix(line, "body.") {
		parts := strings.SplitN(line, " ", 3)
		if len(parts) >= 3 {
			path := strings.TrimPrefix(parts[0], "body.")
			op := parts[1]
			valStr := parts[2]

			operator := "eq"
			switch op {
			case "=", "==":
				operator = "eq"
			case "~=":
				operator = "contains"
			case "~":
				operator = "regex"
			}

			var val any
			// Try to parse as JSON value
			if err := json.Unmarshal([]byte(valStr), &val); err != nil {
				// Treat as string (strip quotes if present)
				val = strings.Trim(valStr, `"`)
			}

			tc.Expect.BodyFields = append(tc.Expect.BodyFields, models.FieldAssertion{
				Path:     path,
				Operator: operator,
				Value:    val,
			})
		}
	}
}

// extractQuoted extracts the first quoted string from a line.
func extractQuoted(line string) string {
	start := strings.Index(line, `"`)
	if start == -1 {
		return ""
	}
	end := strings.Index(line[start+1:], `"`)
	if end == -1 {
		return ""
	}
	return line[start+1 : start+1+end]
}

// generatedHeader is prepended to all .rf files to warn against manual edits.
const generatedHeader = `# ┌──────────────────────────────────────────────────────────────────┐
# │                                                                  │
# │   AUTO-GENERATED BY REFLECT — DO NOT EDIT                        │
# │                                                                  │
# │   This file was automatically generated from a recorded          │
# │   session. Any manual changes will be OVERWRITTEN the next       │
# │   time you run 'reflect record' or 'reflect generate'.           │
# │                                                                  │
# │   To change test expectations, re-record the session or          │
# │   use 'reflect generate' to regenerate from session.yaml.        │
# │                                                                  │
# └──────────────────────────────────────────────────────────────────┘

`

// WriteTestFile writes a TestSuite to an .rf test file.
func WriteTestFile(path string, suite *models.TestSuite) error {
	var b strings.Builder

	b.WriteString(generatedHeader)
	b.WriteString(fmt.Sprintf("suite \"%s\" {\n", suite.Name))
	b.WriteString(fmt.Sprintf("  target \"%s\"\n\n", suite.Target))

	for _, tc := range suite.Tests {
		b.WriteString(fmt.Sprintf("  test \"%s\" {\n", tc.Name))

		// Request block
		b.WriteString("    request {\n")
		b.WriteString(fmt.Sprintf("      %s %s\n", tc.Request.Method, tc.Request.Path))
		for k, v := range tc.Request.Headers {
			b.WriteString(fmt.Sprintf("      header %s: %s\n", k, v))
		}
		if tc.Request.Body != "" {
			b.WriteString("      body {\n")
			for _, line := range strings.Split(tc.Request.Body, "\n") {
				b.WriteString(fmt.Sprintf("        %s\n", line))
			}
			b.WriteString("      }\n")
		}
		b.WriteString("    }\n\n")

		// Response block (recorded response for reference)
		if tc.Response.StatusCode > 0 {
			b.WriteString(fmt.Sprintf("    # Recorded response: %d\n", tc.Response.StatusCode))
			if tc.Response.Body != "" {
				b.WriteString(fmt.Sprintf("    # Body: %s\n", truncate(tc.Response.Body, 80)))
			}
			b.WriteString("\n")
		}

		// Expect block
		b.WriteString("    expect {\n")
		b.WriteString(fmt.Sprintf("      status %d\n", tc.Expect.Status))
		for k, v := range tc.Expect.Headers {
			b.WriteString(fmt.Sprintf("      header %s: %s\n", k, v))
		}
		if tc.Expect.BodyExact != "" {
			b.WriteString("      body {\n")
			for _, line := range strings.Split(tc.Expect.BodyExact, "\n") {
				b.WriteString(fmt.Sprintf("        %s\n", line))
			}
			b.WriteString("      }\n")
		}
		for _, fa := range tc.Expect.BodyFields {
			op := "="
			switch fa.Operator {
			case "contains":
				op = "~="
			case "regex":
				op = "~"
			}
			val, _ := json.Marshal(fa.Value)
			b.WriteString(fmt.Sprintf("      body.%s %s %s\n", fa.Path, op, string(val)))
		}
		b.WriteString("    }\n")
		b.WriteString("  }\n\n")
	}

	b.WriteString("}\n")

	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
