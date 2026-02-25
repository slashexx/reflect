package capture

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"github.com/slashexx/reflect/pkg/models"
)

// Proxy is a recording HTTP reverse proxy.
type Proxy struct {
	TargetURL    *url.URL
	ListenAddr   string
	Session      *Session
	Interactions chan models.Interaction // stream captured interactions
	server       *http.Server
}

// NewProxy creates a new recording reverse proxy.
func NewProxy(target string, listenPort int, session *Session) (*Proxy, error) {
	targetURL, err := url.Parse(target)
	if err != nil {
		return nil, fmt.Errorf("parsing target URL: %w", err)
	}

	p := &Proxy{
		TargetURL:    targetURL,
		ListenAddr:   fmt.Sprintf(":%d", listenPort),
		Session:      session,
		Interactions: make(chan models.Interaction, 256),
	}

	return p, nil
}

// Start begins listening and proxying requests. Blocks until context is cancelled.
func (p *Proxy) Start(ctx context.Context) error {
	reverseProxy := httputil.NewSingleHostReverseProxy(p.TargetURL)
	reverseProxy.Transport = &recordingTransport{
		inner:   http.DefaultTransport,
		proxy:   p,
	}

	// Override director to preserve original path and host
	originalDirector := reverseProxy.Director
	reverseProxy.Director = func(req *http.Request) {
		originalDirector(req)
		req.Host = p.TargetURL.Host
	}

	p.server = &http.Server{
		Addr:    p.ListenAddr,
		Handler: reverseProxy,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		p.server.Shutdown(shutdownCtx)
	}()

	err := p.server.ListenAndServe()
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}

// recordingTransport wraps http.RoundTripper to capture request/response pairs.
type recordingTransport struct {
	inner http.RoundTripper
	proxy *Proxy
}

func (t *recordingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// Capture request body
	var reqBody string
	if req.Body != nil {
		bodyBytes, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, fmt.Errorf("reading request body: %w", err)
		}
		reqBody = string(bodyBytes)
		req.Body = io.NopCloser(bytes.NewReader(bodyBytes))
	}

	// Capture request headers
	reqHeaders := make(map[string]string)
	for k, v := range req.Header {
		reqHeaders[k] = strings.Join(v, ", ")
	}

	// Capture query params
	queryParams := make(map[string]string)
	for k, v := range req.URL.Query() {
		queryParams[k] = strings.Join(v, ", ")
	}

	httpReq := models.HTTPRequest{
		Method:      req.Method,
		Path:        req.URL.Path,
		QueryParams: queryParams,
		Headers:     reqHeaders,
		Body:        reqBody,
	}

	// Time the request
	start := time.Now()
	resp, err := t.inner.RoundTrip(req)
	latency := time.Since(start)

	if err != nil {
		return nil, err
	}

	// Capture response body
	var respBody string
	if resp.Body != nil {
		bodyBytes, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			return nil, fmt.Errorf("reading response body: %w", readErr)
		}
		respBody = string(bodyBytes)
		resp.Body = io.NopCloser(bytes.NewReader(bodyBytes))
	}

	// Capture response headers
	respHeaders := make(map[string]string)
	for k, v := range resp.Header {
		respHeaders[k] = strings.Join(v, ", ")
	}

	httpResp := models.HTTPResponse{
		StatusCode: resp.StatusCode,
		Headers:    respHeaders,
		Body:       respBody,
		LatencyMs:  latency.Milliseconds(),
	}

	interaction := models.Interaction{
		Timestamp: time.Now().UTC(),
		Request:   httpReq,
		Response:  httpResp,
	}

	// Record to session
	t.proxy.Session.AddInteraction(interaction)

	// Stream to TUI
	select {
	case t.proxy.Interactions <- interaction:
	default:
		// Don't block proxy if TUI is slow
	}

	return resp, nil
}
