package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/slashexx/reflect/internal/parser"
	"github.com/slashexx/reflect/internal/replay"
	"github.com/slashexx/reflect/internal/ui"
	"github.com/slashexx/reflect/pkg/models"
	"github.com/spf13/cobra"
)

var (
	replayTests   string
	replayTarget  string
	replayJSON    bool
)

var replayCmd = &cobra.Command{
	Use:   "replay",
	Short: "Execute .rf test files against a target",
	Long:  "Run generated test files against a service and report results with assertions.",
	RunE:  runReplay,
}

func init() {
	replayCmd.Flags().StringVarP(&replayTests, "tests", "t", "", "path to test files or directory")
	replayCmd.Flags().StringVar(&replayTarget, "target", "", "target service URL")
	replayCmd.Flags().BoolVar(&replayJSON, "json", false, "output results as JSON (for CI/CD)")
	replayCmd.MarkFlagRequired("tests")
	replayCmd.MarkFlagRequired("target")
}

func runReplay(cmd *cobra.Command, args []string) error {
	// Discover test files
	testFiles, err := discoverTestFiles(replayTests)
	if err != nil {
		return fmt.Errorf("discovering test files: %w", err)
	}

	if len(testFiles) == 0 {
		fmt.Println(ui.WarnBadge.Render(" NO TESTS "))
		fmt.Println(ui.MutedStyle.Render("  No .test.rf files found."))
		return nil
	}

	// Parse all test files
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

	// Create engine
	engine := replay.NewEngine(replayTarget)
	ctx := context.Background()

	if replayJSON {
		return runReplayJSON(ctx, engine, suites)
	}

	return runReplayTUI(ctx, engine, suites, totalTests)
}

func runReplayTUI(ctx context.Context, engine *replay.Engine, suites []*models.TestSuite, totalTests int) error {
	model := ui.NewReplayerModel(replayTarget, totalTests)
	p := tea.NewProgram(model)

	// Run tests in background, forward results to TUI
	go func() {
		for _, suite := range suites {
			// Create a new engine per suite to get fresh results channel
			suiteEngine := replay.NewEngine(engine.Target)
			go func(s *models.TestSuite) {
				suiteEngine.RunSuite(ctx, s)
			}(suite)

			for result := range suiteEngine.Results {
				p.Send(ui.TestResultMsg(result))
			}
		}
		p.Send(ui.ReplayDoneMsg{})
	}()

	// Run TUI
	finalModel, err := p.Run()
	if err != nil {
		return fmt.Errorf("TUI error: %w", err)
	}

	// Print final report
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

		if report.Failed > 0 {
			allPassed = false
		}

		// Create fresh engine for next suite
		engine = replay.NewEngine(engine.Target)
	}

	if !allPassed {
		os.Exit(1)
	}

	return nil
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
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".test.rf") {
			files = append(files, filepath.Join(path, entry.Name()))
		}
	}

	return files, nil
}
