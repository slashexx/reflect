package models

// TestSuite is a collection of test cases generated from a recording session.
type TestSuite struct {
	Name    string     `yaml:"name" json:"name"`
	Target  string     `yaml:"target" json:"target"`
	Tests   []TestCase `yaml:"tests" json:"tests"`
}

// TestCase defines a single replayable test with request and expected response.
type TestCase struct {
	Name     string      `yaml:"name" json:"name"`
	Request  TestRequest `yaml:"request" json:"request"`
	Response TestResponse `yaml:"response" json:"response"`
	Expect   Expectation `yaml:"expect" json:"expect"`
}

// TestRequest is the HTTP request to send during replay.
type TestRequest struct {
	Method  string            `yaml:"method" json:"method"`
	Path    string            `yaml:"path" json:"path"`
	Headers map[string]string `yaml:"headers,omitempty" json:"headers,omitempty"`
	Body    string            `yaml:"body,omitempty" json:"body,omitempty"`
}

// TestResponse stores the recorded response for reference.
type TestResponse struct {
	StatusCode int               `yaml:"status_code" json:"status_code"`
	Headers    map[string]string `yaml:"headers,omitempty" json:"headers,omitempty"`
	Body       string            `yaml:"body,omitempty" json:"body,omitempty"`
}

// Expectation defines what to assert about the response during replay.
type Expectation struct {
	Status     int               `yaml:"status" json:"status"`
	Headers    map[string]string `yaml:"headers,omitempty" json:"headers,omitempty"`
	BodyExact  string            `yaml:"body_exact,omitempty" json:"body_exact,omitempty"`
	BodyFields []FieldAssertion  `yaml:"body_fields,omitempty" json:"body_fields,omitempty"`
}

// FieldAssertion checks a specific field in the response body.
type FieldAssertion struct {
	Path     string `yaml:"path" json:"path"`         // JSONPath-like: "id", "user.name", "items[0].price"
	Operator string `yaml:"operator" json:"operator"` // "eq", "contains", "regex", "exists"
	Value    any    `yaml:"value" json:"value"`
}
