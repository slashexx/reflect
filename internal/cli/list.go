package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/slashexx/reflect/internal/capture"
	"github.com/slashexx/reflect/internal/ui"
	"github.com/spf13/cobra"
)

var listDir string

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List recorded sessions",
	RunE:  runList,
}

func init() {
	listCmd.Flags().StringVarP(&listDir, "dir", "d", ".", "directory to scan for sessions")
}

func runList(cmd *cobra.Command, args []string) error {
	sessionsDir := filepath.Join(listDir, ".reflect", "sessions")

	entries, err := os.ReadDir(sessionsDir)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println()
			fmt.Println(ui.MutedStyle.Render("  No recorded sessions found."))
			fmt.Println(ui.MutedStyle.Render("  Run `reflect record -t <target>` to start recording."))
			fmt.Println()
			return nil
		}
		return fmt.Errorf("reading sessions directory: %w", err)
	}

	type sessionInfo struct {
		name    string
		target  string
		count   int
		date    string
	}

	var sessions []sessionInfo

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		sessionDir := filepath.Join(sessionsDir, entry.Name())
		sess, err := capture.LoadSession(sessionDir)
		if err != nil {
			continue
		}

		sessions = append(sessions, sessionInfo{
			name:   sess.Name,
			target: sess.Target,
			count:  sess.InteractionCount,
			date:   sess.StartedAt.Format("2006-01-02 15:04"),
		})
	}

	if len(sessions) == 0 {
		fmt.Println()
		fmt.Println(ui.MutedStyle.Render("  No recorded sessions found."))
		fmt.Println()
		return nil
	}

	sort.Slice(sessions, func(i, j int) bool {
		return sessions[i].date > sessions[j].date
	})

	// Print table
	fmt.Println()
	fmt.Println(ui.TitleStyle.Render("  Recorded Sessions"))
	fmt.Println()

	nameH := lipgloss.NewStyle().Bold(true).Foreground(ui.Primary).Width(25).Render("NAME")
	targetH := lipgloss.NewStyle().Bold(true).Foreground(ui.Primary).Width(30).Render("TARGET")
	countH := lipgloss.NewStyle().Bold(true).Foreground(ui.Primary).Width(10).Render("REQUESTS")
	dateH := lipgloss.NewStyle().Bold(true).Foreground(ui.Primary).Width(18).Render("DATE")

	fmt.Printf("  %s%s%s%s\n", nameH, targetH, countH, dateH)
	fmt.Println("  " + ui.DimStyle.Render(strings.Repeat("─", 83)))

	for _, s := range sessions {
		name := lipgloss.NewStyle().Width(25).Foreground(ui.White).Render(s.name)
		target := lipgloss.NewStyle().Width(30).Foreground(ui.Muted).Render(s.target)
		count := lipgloss.NewStyle().Width(10).Foreground(ui.Secondary).Render(fmt.Sprintf("%d", s.count))
		date := lipgloss.NewStyle().Width(18).Foreground(ui.Dim).Render(s.date)

		fmt.Printf("  %s%s%s%s\n", name, target, count, date)
	}

	fmt.Println()
	return nil
}
