package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/slashexx/reflect/internal/capture"
	"github.com/slashexx/reflect/internal/generate"
	"github.com/slashexx/reflect/internal/parser"
	"github.com/slashexx/reflect/internal/replay"
	"github.com/slashexx/reflect/internal/testutil"
)

func TestFullPipeline(t *testing.T) {
	// 1. Start sample server
	srv := testutil.StartSampleServer(18080)
	defer srv.Shutdown(context.Background())
	time.Sleep(100 * time.Millisecond)

	tmpDir := t.TempDir()

	// 2. Create recording session
	session, err := capture.NewSession("test-session", "http://localhost:18080", tmpDir, 19090)
	if err != nil {
		t.Fatalf("creating session: %v", err)
	}

	// 3. Start proxy
	proxy, err := capture.NewProxy("http://localhost:18080", 19090, session)
	if err != nil {
		t.Fatalf("creating proxy: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go proxy.Start(ctx)
	time.Sleep(200 * time.Millisecond)

	// 4. Send requests through proxy
	client := &http.Client{Timeout: 5 * time.Second}
	proxyURL := "http://localhost:19090"

	requests := []struct {
		method string
		path   string
		body   string
	}{
		{"GET", "/api/health", ""},
		{"GET", "/api/users", ""},
		{"GET", "/api/users/1", ""},
		{"POST", "/api/users", `{"name":"Charlie","email":"charlie@example.com"}`},
	}

	for _, r := range requests {
		var bodyReader io.Reader
		if r.body != "" {
			bodyReader = strings.NewReader(r.body)
		}

		req, err := http.NewRequest(r.method, proxyURL+r.path, bodyReader)
		if err != nil {
			t.Fatalf("building request: %v", err)
		}
		if r.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}

		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("sending request %s %s: %v", r.method, r.path, err)
		}
		resp.Body.Close()
	}

	// 5. Stop proxy and save session
	cancel()
	time.Sleep(100 * time.Millisecond)

	if err := session.Stop(); err != nil {
		t.Fatalf("stopping session: %v", err)
	}

	if session.Count() != len(requests) {
		t.Fatalf("expected %d interactions, got %d", len(requests), session.Count())
	}
	t.Logf("Recorded %d interactions", session.Count())

	// 6. Load session and generate test files
	loaded, err := capture.LoadSession(session.OutputDir)
	if err != nil {
		t.Fatalf("loading session: %v", err)
	}

	testDir := filepath.Join(tmpDir, "tests")
	if err := os.MkdirAll(testDir, 0o755); err != nil {
		t.Fatalf("creating test dir: %v", err)
	}

	result, err := generate.Generate(loaded, testDir, true)
	if err != nil {
		t.Fatalf("generating tests: %v", err)
	}

	t.Logf("Generated %d test files with %d test cases", result.TestFiles, result.TestCases)

	if result.TestFiles == 0 {
		t.Fatal("expected at least 1 test file")
	}

	// 7. Verify .test.rf files can be parsed
	entries, err := os.ReadDir(testDir)
	if err != nil {
		t.Fatalf("reading test dir: %v", err)
	}

	var testFiles []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".test.rf") {
			testFiles = append(testFiles, filepath.Join(testDir, e.Name()))
		}
	}

	if len(testFiles) == 0 {
		t.Fatal("no .test.rf files generated")
	}

	// Print a sample .rf file
	for _, f := range testFiles {
		data, _ := os.ReadFile(f)
		t.Logf("Generated file %s:\n%s", filepath.Base(f), string(data))
	}

	// 8. Start a fresh server and replay
	srv2 := testutil.StartSampleServer(18081)
	defer srv2.Shutdown(context.Background())
	time.Sleep(100 * time.Millisecond)

	for _, f := range testFiles {
		suite, err := parser.ParseTestFile(f)
		if err != nil {
			t.Fatalf("parsing test file %s: %v", f, err)
		}

		engine := replay.NewEngine("http://localhost:18081")
		report := engine.RunSuite(context.Background(), suite)

		for _, r := range report.Results {
			status := "PASS"
			if !r.Passed {
				status = "FAIL"
				for _, a := range r.Assertions {
					if !a.Passed {
						t.Logf("  Assertion failed: %s - expected=%s actual=%s", a.Path, a.Expected, a.Actual)
					}
				}
			}
			t.Logf("  %s  %s  (%dms)", status, r.TestName, r.DurationMs)
		}

		fmt.Printf("Suite: %s — %d/%d passed\n", suite.Name, report.Passed, report.Total)
	}
}
