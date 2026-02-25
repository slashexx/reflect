package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/slashexx/reflect/internal/capture"
	"github.com/slashexx/reflect/internal/ui"
	"github.com/spf13/cobra"
)

var (
	recordTarget  string
	recordPort    int
	recordOutput  string
	recordSession string
)

var recordCmd = &cobra.Command{
	Use:   "record",
	Short: "Start recording HTTP traffic",
	Long:  "Start a reverse proxy that records all HTTP request/response pairs passing through it.",
	RunE:  runRecord,
}

func init() {
	recordCmd.Flags().StringVarP(&recordTarget, "target", "t", "", "target service URL (e.g., http://localhost:8080)")
	recordCmd.Flags().IntVarP(&recordPort, "port", "p", 9090, "proxy listen port")
	recordCmd.Flags().StringVarP(&recordOutput, "output", "o", ".", "output directory for recordings")
	recordCmd.Flags().StringVarP(&recordSession, "session", "s", "", "session name (auto-generated if empty)")
	recordCmd.MarkFlagRequired("target")
}

func runRecord(cmd *cobra.Command, args []string) error {
	// Create session
	session, err := capture.NewSession(recordSession, recordTarget, recordOutput, recordPort)
	if err != nil {
		return fmt.Errorf("creating session: %w", err)
	}

	// Create proxy
	proxy, err := capture.NewProxy(recordTarget, recordPort, session)
	if err != nil {
		return fmt.Errorf("creating proxy: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle OS signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// Start proxy in background
	proxyErr := make(chan error, 1)
	go func() {
		proxyErr <- proxy.Start(ctx)
	}()

	proxyAddr := fmt.Sprintf("http://localhost:%d", recordPort)

	// Start TUI
	model := ui.NewRecorderModel(session.Meta.Name, recordTarget, proxyAddr)
	p := tea.NewProgram(model)

	// Forward interactions from proxy to TUI
	go func() {
		for interaction := range proxy.Interactions {
			p.Send(ui.InteractionMsg(interaction))
		}
	}()

	// Handle signals → stop TUI
	go func() {
		select {
		case <-sigCh:
			p.Send(ui.StopMsg{})
		case <-ctx.Done():
		}
	}()

	// Run TUI (blocks until quit)
	if _, err := p.Run(); err != nil {
		cancel()
		return fmt.Errorf("TUI error: %w", err)
	}

	// Stop proxy and save session
	cancel()

	if err := session.Stop(); err != nil {
		return fmt.Errorf("saving session: %w", err)
	}

	// Print summary
	fmt.Println()
	fmt.Println(ui.SuccessBadge.Render(" SESSION SAVED "))
	fmt.Println()
	fmt.Printf("  Session:      %s\n", session.Meta.Name)
	fmt.Printf("  Interactions: %d\n", session.Count())
	fmt.Printf("  Output:       %s\n", session.OutputDir)
	fmt.Println()
	fmt.Println(ui.MutedStyle.Render(fmt.Sprintf("  Run `reflect generate -i %s` to create test files.", session.OutputDir)))
	fmt.Println()

	return nil
}
