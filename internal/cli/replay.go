package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/slashexx/reflect/internal/capture"
	"github.com/slashexx/reflect/internal/parser"
	"github.com/slashexx/reflect/internal/replay"
	"github.com/slashexx/reflect/internal/ui"
	"github.com/slashexx/reflect/pkg/models"
	"github.com/spf13/cobra"
)

var (
	replayTests  string
	replayTarget string
	replayJSON   bool
	replayOutput string
	replayName   string
)

var replayCmd = &cobra.Command{
	Use:   "replay [session-name]",
	Short: "Replay recorded tests against your app",
	Long: `Replay recorded tests. With no flags, reads session config and manages your app automatically.

  reflect replay              — replays the most recent session (auto-starts app)
  reflect replay demo         — replays the "demo" session (auto-starts app)
  reflect replay -t <path> --target <url>  — legacy mode (manual target, no app management)`,
	Args: cobra.MaximumNArgs(1),
	RunE: runReplay,
}

func init() {
	replayCmd.Flags().StringVarP(&replayTests, "tests", "t", "", "path to test files or directory (legacy mode)")
	replayCmd.Flags().StringVar(&replayTarget, "target", "", "target service URL (legacy mode)")
	replayCmd.Flags().BoolVar(&replayJSON, "json", false, "output results as JSON (for CI/CD)")
	replayCmd.Flags().StringVarP(&replayOutput, "output", "o", ".", "directory for saving replay results")
	replayCmd.Flags().StringVarP(&replayName, "session", "s", "", "session name to replay")
}

func runReplay(cmd *cobra.Command, args []string) error {
	// Legacy mode: --tests and --target provided explicitly
	if replayTests != "" && replayTarget != "" {
		return runReplayLegacy()
	}

	// If only one of tests/target is provided, that's an error
	if replayTests != "" || replayTarget != "" {
		return fmt.Errorf("legacy mode requires both --tests and --target flags")
	}

	// Automatic mode: resolve session and manage app lifecycle
	sessionName := replayName
	if len(args) > 0 {
		sessionName = args[0]
	}

	return runReplayManaged(sessionName)
}

// runReplayManaged handles automatic replay with app lifecycle management.
func runReplayManaged(sessionName string) error {
	sessionDir, err := resolveSessionDir(sessionName, replayOutput)
	if err != nil {
		return err
	}

	// Load session metadata
	sess, err := capture.LoadSession(sessionDir)
	if err != nil {
		return fmt.Errorf("loading session: %w", err)
	}

	// Discover .rf test files in the session directory
	testFiles, err := discoverTestFiles(sessionDir)
	if err != nil {
		return fmt.Errorf("discovering test files: %w", err)
	}
	if len(testFiles) == 0 {
		fmt.Println(ui.WarnBadge.Render(" NO TESTS "))
		fmt.Println(ui.MutedStyle.Render("  No .rf files found in " + sessionDir))
		fmt.Println(ui.MutedStyle.Render("  Run `reflect record` first to generate tests."))
		return nil
	}

	// Parse test files
	var suites []*models.TestSuite
	totalTests := 0
	for _, f := range testFiles {
		suite, err := parser.ParseTestFile(f)
		if err != nil {
			return fmt.Errorf("parsing %s: %w", f, err)
		}
		suites = append(suites, suite)
		totalTests += len(suite.Tests)
	}

	fmt.Println()
	fmt.Println(ui.InfoBadge.Render(" REPLAY ") + fmt.Sprintf("  Session: %s (%d tests)", sess.Name, totalTests))

	// Determine target URL — start app if we have a run command
	target := ""
	var cleanup func()

	if sess.RunCommand != "" && sess.AppPort > 0 {
		internalPort := pickInternalPort(sess.AppPort)
		target = fmt.Sprintf("http://localhost:%d", internalPort)

		portEnv := sess.PortEnv
		if portEnv == "" {
			portEnv = "PORT"
		}

		fmt.Printf("  Starting app (internal port %d)...\n", internalPort)

		appCmd, err := startApp(sess.RunCommand, map[string]string{
			portEnv: fmt.Sprintf("%d", internalPort),
		})
		if err != nil {
			return fmt.Errorf("starting app: %w", err)
		}
		_ = appCmd

		// Wait for app
		healthURL := fmt.Sprintf("http://localhost:%d/", internalPort)
		if err := waitForApp(healthURL, 30*time.Second); err != nil {
			fmt.Println(ui.WarnBadge.Render(" TIMEOUT ") + "  " + err.Error())
		} else {
			fmt.Println(ui.SuccessBadge.Render(" APP READY "))
		}

		cleanup = func() {
			if sess.StopCommand != "" {
				fmt.Printf("  Stopping app: %s\n", sess.StopCommand)
				if err := stopApp(sess.StopCommand); err != nil {
					fmt.Println(ui.WarnBadge.Render(" STOP FAILED ") + "  " + err.Error())
				} else {
					fmt.Println(ui.SuccessBadge.Render(" APP STOPPED "))
				}
			}
		}
	} else {
		// No run command stored — fall back to original target from recording
		target = sess.Target
		if target == "" {
			return fmt.Errorf("session has no run command or target URL — use legacy mode: reflect replay -t <tests> --target <url>")
		}
		fmt.Println(ui.MutedStyle.Render(fmt.Sprintf("  No run command stored — replaying against recorded target: %s", target)))
		cleanup = func() {}
	}

	defer cleanup()

	fmt.Println()

	// Run tests
	engine := replay.NewEngine(target)
	ctx := context.Background()

	if replayJSON {
		return runReplayJSON(ctx, engine, suites)
	}

	return runReplayTUI(ctx, engine, suites, totalTests, target)
}

// resolveSessionDir finds the session directory by name or picks the most recent.
func resolveSessionDir(name, outputDir string) (string, error) {
	recordDir := filepath.Join(outputDir, "reflect", "record")

	if name != "" {
		dir := filepath.Join(recordDir, name)
		if _, err := os.Stat(filepath.Join(dir, "session.yaml")); err != nil {
			return "", fmt.Errorf("session %q not found at %s", name, dir)
		}
		return dir, nil
	}

	// No name provided — pick the most recent session
	entries, err := os.ReadDir(recordDir)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("no recorded sessions found — run `reflect record` first")
		}
		return "", fmt.Errorf("reading sessions directory: %w", err)
	}

	type sessionEntry struct {
		dir  string
		time time.Time
	}

	var sessions []sessionEntry
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(recordDir, entry.Name())
		sess, err := capture.LoadSession(dir)
		if err != nil {
			continue
		}
		sessions = append(sessions, sessionEntry{dir: dir, time: sess.StartedAt})
	}

	if len(sessions) == 0 {
		return "", fmt.Errorf("no recorded sessions found — run `reflect record` first")
	}

	sort.Slice(sessions, func(i, j int) bool {
		return sessions[i].time.After(sessions[j].time)
	})

	return sessions[0].dir, nil
}

// runReplayLegacy handles the explicit --tests + --target mode.
func runReplayLegacy() error {
	testFiles, err := discoverTestFiles(replayTests)
	if err != nil {
		return fmt.Errorf("discovering test files: %w", err)
	}

	if len(testFiles) == 0 {
		fmt.Println(ui.WarnBadge.Render(" NO TESTS "))
		fmt.Println(ui.MutedStyle.Render("  No .rf files found."))
		return nil
	}

	var suites []*models.TestSuite
	totalTests := 0
	for _, f := range testFiles {
		suite, err := parser.ParseTestFile(f)
		if err != nil {
			return fmt.Errorf("parsing %s: %w", f, err)
		}
		suites = append(suites, suite)
		totalTests += len(suite.Tests)
	}

	engine := replay.NewEngine(replayTarget)
	ctx := context.Background()

	if replayJSON {
		return runReplayJSON(ctx, engine, suites)
	}

	return runReplayTUI(ctx, engine, suites, totalTests, replayTarget)
}

func runReplayTUI(ctx context.Context, engine *replay.Engine, suites []*models.TestSuite, totalTests int, target string) error {
	model := ui.NewReplayerModel(target, totalTests)
	p := tea.NewProgram(model)

	var reports []*models.ReplayReport

	go func() {
		for _, suite := range suites {
			suiteEngine := replay.NewEngine(engine.Target)
			go func(s *models.TestSuite) {
				report := suiteEngine.RunSuite(ctx, s)
				reports = append(reports, report)
			}(suite)

			for result := range suiteEngine.Results {
				p.Send(ui.TestResultMsg(result))
			}
		}
		p.Send(ui.ReplayDoneMsg{})
	}()

	finalModel, err := p.Run()
	if err != nil {
		return fmt.Errorf("TUI error: %w", err)
	}

	for _, report := range reports {
		saveReplayReport(report)
	}

	rm := finalModel.(ui.ReplayerModel)
	allPassed := true
	for _, r := range rm.Results {
		if !r.Passed {
			allPassed = false
			break
		}
	}

	if !allPassed {
		os.Exit(1)
	}

	return nil
}

func runReplayJSON(ctx context.Context, engine *replay.Engine, suites []*models.TestSuite) error {
	allPassed := true

	for _, suite := range suites {
		report := engine.RunSuite(ctx, suite)
		output, err := replay.FormatJSON(report)
		if err != nil {
			return err
		}
		fmt.Println(output)

		saveReplayReport(report)

		if report.Failed > 0 {
			allPassed = false
		}

		engine = replay.NewEngine(engine.Target)
	}

	if !allPassed {
		os.Exit(1)
	}

	return nil
}

func saveReplayReport(report *models.ReplayReport) {
	replayDir := filepath.Join(replayOutput, "reflect", "replay")
	if err := os.MkdirAll(replayDir, 0o755); err != nil {
		fmt.Println(ui.WarnBadge.Render(" SAVE FAILED "))
		fmt.Println(ui.MutedStyle.Render(fmt.Sprintf("  Could not create replay directory: %s", err)))
		return
	}

	ts := time.Now().Format("20060102_150405")
	name := sanitizeReplayName(report.SessionName)
	filename := fmt.Sprintf("%s_%s.json", name, ts)
	outPath := filepath.Join(replayDir, filename)

	output, err := replay.FormatJSON(report)
	if err != nil {
		fmt.Println(ui.WarnBadge.Render(" SAVE FAILED "))
		fmt.Println(ui.MutedStyle.Render(fmt.Sprintf("  Could not format report: %s", err)))
		return
	}

	if err := os.WriteFile(outPath, []byte(output), 0o644); err != nil {
		fmt.Println(ui.WarnBadge.Render(" SAVE FAILED "))
		fmt.Println(ui.MutedStyle.Render(fmt.Sprintf("  Could not write report: %s", err)))
		return
	}

	fmt.Println(ui.MutedStyle.Render(fmt.Sprintf("  Results saved to %s", outPath)))
}

func sanitizeReplayName(s string) string {
	s = strings.ToLower(s)
	replacer := strings.NewReplacer("/", "-", " ", "-", ".", "-")
	return replacer.Replace(s)
}

func discoverTestFiles(path string) ([]string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	if !info.IsDir() {
		return []string{path}, nil
	}

	var files []string
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".rf") {
			files = append(files, filepath.Join(path, entry.Name()))
		}
	}

	return files, nil
}
