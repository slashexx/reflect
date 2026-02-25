package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/slashexx/reflect/internal/capture"
	"github.com/slashexx/reflect/internal/generate"
	"github.com/slashexx/reflect/internal/ui"
	"github.com/spf13/cobra"
)

var (
	recordTarget  string
	recordPort    int
	recordOutput  string
	recordSession string
	recordRun     string
	recordStop    string
	recordPortEnv string
)

var recordCmd = &cobra.Command{
	Use:   "record",
	Short: "Start recording HTTP traffic",
	Long:  "Record all HTTP traffic to your app. Runs interactive setup if no flags are provided.",
	RunE:  runRecord,
}

func init() {
	recordCmd.Flags().StringVarP(&recordTarget, "target", "t", "", "target service URL (legacy mode — skips interactive setup)")
	recordCmd.Flags().IntVarP(&recordPort, "port", "p", 0, "app port to record on")
	recordCmd.Flags().StringVarP(&recordOutput, "output", "o", ".", "output directory for recordings")
	recordCmd.Flags().StringVarP(&recordSession, "session", "s", "", "session name (auto-generated if empty)")
	recordCmd.Flags().StringVar(&recordRun, "run", "", "command to start your app")
	recordCmd.Flags().StringVar(&recordStop, "stop", "", "command to stop your app")
	recordCmd.Flags().StringVar(&recordPortEnv, "port-env", "PORT", "env var that controls your app's listen port")
}

func runRecord(cmd *cobra.Command, args []string) error {
	// Legacy mode: --target provided explicitly → old behavior (direct proxy, no app management)
	if recordTarget != "" {
		return runRecordLegacy()
	}

	// Interactive mode: collect config via prompts or flags
	cfg, err := resolveRecordConfig(cmd)
	if err != nil {
		return err
	}

	return runRecordManaged(cfg)
}

// resolveRecordConfig builds config from flags, prompting for anything missing.
func resolveRecordConfig(cmd *cobra.Command) (*RecordConfig, error) {
	// If --run flag is provided, use all flags (scripted mode)
	if recordRun != "" {
		port := recordPort
		if port == 0 {
			port = 8080
		}
		return &RecordConfig{
			RunCommand:  recordRun,
			StopCommand: recordStop,
			AppPort:     port,
			PortEnv:     recordPortEnv,
			SessionName: recordSession,
		}, nil
	}

	// No flags → interactive prompts
	ShowBanner()
	return promptRecordConfig()
}

// runRecordManaged handles the new interactive flow with port swap and app lifecycle.
func runRecordManaged(cfg *RecordConfig) error {
	internalPort := pickInternalPort(cfg.AppPort)
	target := fmt.Sprintf("http://localhost:%d", internalPort)
	listenPort := cfg.AppPort

	// Create session
	session, err := capture.NewSession(cfg.SessionName, target, recordOutput, listenPort)
	if err != nil {
		return fmt.Errorf("creating session: %w", err)
	}

	// Start proxy FIRST on the user's app port
	proxy, err := capture.NewProxy(target, listenPort, session)
	if err != nil {
		return fmt.Errorf("creating proxy: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	proxyErr := make(chan error, 1)
	go func() {
		proxyErr <- proxy.Start(ctx)
	}()

	// Brief pause to let proxy bind
	time.Sleep(100 * time.Millisecond)

	select {
	case err := <-proxyErr:
		if err != nil {
			return fmt.Errorf("proxy failed to start on port %d (is it in use?): %w", listenPort, err)
		}
	default:
	}

	fmt.Println()
	fmt.Println(ui.SuccessBadge.Render(" PROXY READY ") + fmt.Sprintf("  Recording on :%d", listenPort))

	// Start the user's app with port redirected
	fmt.Printf("  Starting app (internal port %d)...\n", internalPort)

	appCmd, err := startApp(cfg.RunCommand, map[string]string{
		cfg.PortEnv: fmt.Sprintf("%d", internalPort),
	})
	if err != nil {
		cancel()
		return fmt.Errorf("starting app: %w", err)
	}
	_ = appCmd // kept for reference; stop command handles cleanup

	// Wait for app to be ready
	healthURL := fmt.Sprintf("http://localhost:%d/", internalPort)
	fmt.Printf("  Waiting for app at %s...\n", healthURL)

	if err := waitForApp(healthURL, 30*time.Second); err != nil {
		cancel()
		fmt.Println(ui.WarnBadge.Render(" TIMEOUT ") + "  " + err.Error())
		fmt.Println(ui.MutedStyle.Render("  Your app may need more time to start, or the port env var may not be working."))
		fmt.Println(ui.MutedStyle.Render(fmt.Sprintf("  Expected app on :%d (set via %s=%d)", internalPort, cfg.PortEnv, internalPort)))
		// Don't abort — let user decide
	} else {
		fmt.Println(ui.SuccessBadge.Render(" APP READY "))
	}

	fmt.Println()
	fmt.Println(ui.InfoBadge.Render(" SEND TRAFFIC ") +
		ui.TitleStyle.Render(fmt.Sprintf("  http://localhost:%d", listenPort)))
	fmt.Println(ui.MutedStyle.Render("  Traffic is being recorded transparently."))
	fmt.Println()

	// Handle OS signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// Start TUI
	proxyAddr := fmt.Sprintf("http://localhost:%d", listenPort)
	model := ui.NewRecorderModel(session.Meta.Name, proxyAddr, proxyAddr)
	p := tea.NewProgram(model, tea.WithAltScreen())

	go func() {
		for interaction := range proxy.Interactions {
			p.Send(ui.InteractionMsg(interaction))
		}
	}()

	go func() {
		select {
		case <-sigCh:
			p.Send(ui.StopMsg{})
		case <-ctx.Done():
		}
	}()

	if _, err := p.Run(); err != nil {
		cancel()
		return fmt.Errorf("TUI error: %w", err)
	}

	// Stop proxy and save
	cancel()

	// Persist lifecycle config so replay can auto-manage the app
	session.Meta.RunCommand = cfg.RunCommand
	session.Meta.StopCommand = cfg.StopCommand
	session.Meta.AppPort = cfg.AppPort
	session.Meta.PortEnv = cfg.PortEnv

	if err := session.Stop(); err != nil {
		return fmt.Errorf("saving session: %w", err)
	}

	// Print summary
	printRecordSummary(session)

	// Stop the app
	if cfg.StopCommand != "" {
		fmt.Printf("  Stopping app: %s\n", cfg.StopCommand)
		if err := stopApp(cfg.StopCommand); err != nil {
			fmt.Println(ui.WarnBadge.Render(" STOP FAILED ") + "  " + err.Error())
		} else {
			fmt.Println(ui.SuccessBadge.Render(" APP STOPPED "))
		}
	}

	fmt.Println()
	return nil
}

// runRecordLegacy is the original behavior: explicit --target, proxy on --port.
func runRecordLegacy() error {
	if recordPort == 0 {
		recordPort = 9090
	}

	session, err := capture.NewSession(recordSession, recordTarget, recordOutput, recordPort)
	if err != nil {
		return fmt.Errorf("creating session: %w", err)
	}

	proxy, err := capture.NewProxy(recordTarget, recordPort, session)
	if err != nil {
		return fmt.Errorf("creating proxy: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	proxyErr := make(chan error, 1)
	go func() {
		proxyErr <- proxy.Start(ctx)
	}()

	proxyAddr := fmt.Sprintf("http://localhost:%d", recordPort)

	model := ui.NewRecorderModel(session.Meta.Name, recordTarget, proxyAddr)
	p := tea.NewProgram(model, tea.WithAltScreen())

	go func() {
		for interaction := range proxy.Interactions {
			p.Send(ui.InteractionMsg(interaction))
		}
	}()

	go func() {
		select {
		case <-sigCh:
			p.Send(ui.StopMsg{})
		case <-ctx.Done():
		}
	}()

	if _, err := p.Run(); err != nil {
		cancel()
		return fmt.Errorf("TUI error: %w", err)
	}

	cancel()

	if err := session.Stop(); err != nil {
		return fmt.Errorf("saving session: %w", err)
	}

	printRecordSummary(session)
	fmt.Println()
	return nil
}

func printRecordSummary(session *capture.Session) {
	fmt.Println()

	if session.Count() == 0 {
		fmt.Println(ui.WarnBadge.Render(" NO TRAFFIC "))
		fmt.Println(ui.MutedStyle.Render("  No HTTP interactions were recorded."))
		fmt.Println(ui.MutedStyle.Render("  Send requests to your app while recording next time."))

		// Clean up empty session directory
		os.RemoveAll(session.OutputDir)
		return
	}

	fmt.Println(ui.SuccessBadge.Render(" SESSION SAVED "))
	fmt.Println()
	fmt.Printf("  Session:      %s\n", session.Meta.Name)
	fmt.Printf("  Interactions: %d\n", session.Count())
	fmt.Printf("  Output:       %s\n", session.OutputDir)

	loaded, loadErr := capture.LoadSession(session.OutputDir)
	if loadErr != nil {
		fmt.Println()
		fmt.Println(ui.WarnBadge.Render(" GENERATE SKIPPED "))
		fmt.Println(ui.MutedStyle.Render(fmt.Sprintf("  Could not load session: %s", loadErr)))
	} else {
		genResult, genErr := generate.Generate(loaded, session.OutputDir, true)
		if genErr != nil {
			fmt.Println()
			fmt.Println(ui.WarnBadge.Render(" GENERATE FAILED "))
			fmt.Println(ui.MutedStyle.Render(fmt.Sprintf("  %s", genErr)))
		} else {
			fmt.Printf("  Test files:   %d (%d test cases)\n", genResult.TestFiles, genResult.TestCases)
		}
	}

	fmt.Println()
	fmt.Println(ui.MutedStyle.Render(fmt.Sprintf("  Run `reflect replay %s` to execute tests.", session.Meta.Name)))
}
