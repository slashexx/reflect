package models

import "time"

// Session represents a complete recording session.
type Session struct {
	ID               string        `yaml:"id" json:"id"`
	Name             string        `yaml:"name" json:"name"`
	Target           string        `yaml:"target" json:"target"`
	ProxyPort        int           `yaml:"proxy_port" json:"proxy_port"`
	StartedAt        time.Time     `yaml:"started_at" json:"started_at"`
	EndedAt          time.Time     `yaml:"ended_at" json:"ended_at"`
	InteractionCount int           `yaml:"interaction_count" json:"interaction_count"`
	RunCommand       string        `yaml:"run_command,omitempty" json:"run_command,omitempty"`
	StopCommand      string        `yaml:"stop_command,omitempty" json:"stop_command,omitempty"`
	AppPort          int           `yaml:"app_port,omitempty" json:"app_port,omitempty"`
	PortEnv          string        `yaml:"port_env,omitempty" json:"port_env,omitempty"`
	Interactions     []Interaction `yaml:"interactions,omitempty" json:"interactions,omitempty"`
}

// Interaction is a single recorded HTTP request/response pair.
type Interaction struct {
	ID        string       `yaml:"id" json:"id"`
	Timestamp time.Time    `yaml:"timestamp" json:"timestamp"`
	Request   HTTPRequest  `yaml:"request" json:"request"`
	Response  HTTPResponse `yaml:"response" json:"response"`
}

// HTTPRequest captures the full details of an inbound HTTP request.
type HTTPRequest struct {
	Method      string            `yaml:"method" json:"method"`
	Path        string            `yaml:"path" json:"path"`
	QueryParams map[string]string `yaml:"query_params,omitempty" json:"query_params,omitempty"`
	Headers     map[string]string `yaml:"headers,omitempty" json:"headers,omitempty"`
	Body        string            `yaml:"body,omitempty" json:"body,omitempty"`
}

// HTTPResponse captures the full details of an HTTP response.
type HTTPResponse struct {
	StatusCode int               `yaml:"status_code" json:"status_code"`
	Headers    map[string]string `yaml:"headers,omitempty" json:"headers,omitempty"`
	Body       string            `yaml:"body,omitempty" json:"body,omitempty"`
	LatencyMs  int64             `yaml:"latency_ms" json:"latency_ms"`
}
