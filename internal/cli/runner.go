package cli

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"time"
)

// startApp runs the user's start command synchronously with full terminal
// passthrough so the user sees build/startup logs. Returns after the command finishes.
func startApp(command string, envOverrides map[string]string) (*exec.Cmd, error) {
	shell, flag := shellCommand()
	cmd := exec.Command(shell, flag, command)

	cmd.Env = os.Environ()
	for k, v := range envOverrides {
		cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
	}

	// Full terminal passthrough — stdin too, so tools like docker compose
	// detect an interactive TTY and show build progress / pull status.
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Println()
	fmt.Printf("  $ %s\n\n", command)

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("command failed: %w", err)
	}

	fmt.Println()
	return cmd, nil
}

// stopApp runs the user's stop command synchronously.
func stopApp(command string) error {
	shell, flag := shellCommand()
	cmd := exec.Command(shell, flag, command)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// waitForApp polls the app URL until it responds or timeout is reached.
func waitForApp(url string, timeout time.Duration) error {
	client := &http.Client{Timeout: 2 * time.Second}
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		resp, err := client.Get(url)
		if err == nil {
			resp.Body.Close()
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}

	return fmt.Errorf("app not ready at %s after %s", url, timeout)
}

// isPortFree checks if a TCP port is available.
func isPortFree(port int) bool {
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return false
	}
	ln.Close()
	return true
}

// pickInternalPort returns an available port for the app to use internally.
func pickInternalPort(appPort int) int {
	candidate := appPort + 10000
	if candidate > 65535 {
		candidate = appPort + 1000
	}
	if isPortFree(candidate) {
		return candidate
	}
	// Fallback: let OS pick
	ln, err := net.Listen("tcp", ":0")
	if err != nil {
		return candidate
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	return port
}

func shellCommand() (string, string) {
	if runtime.GOOS == "windows" {
		return "cmd", "/C"
	}
	return "sh", "-c"
}
