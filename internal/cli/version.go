package cli

import (
	"fmt"
	"runtime"

	"github.com/charmbracelet/lipgloss"
	"github.com/slashexx/reflect/internal/ui"
	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		label := lipgloss.NewStyle().
			Bold(true).
			Foreground(ui.Muted)

		value := lipgloss.NewStyle().
			Foreground(ui.Primary)

		fmt.Println()
		fmt.Println(ui.TitleStyle.Render("  Reflect"))
		fmt.Println()
		fmt.Printf("  %s  %s\n", label.Render("Version:"), value.Render(buildVersion))
		fmt.Printf("  %s   %s\n", label.Render("Commit:"), value.Render(buildCommit))
		fmt.Printf("  %s    %s\n", label.Render("Built:"), value.Render(buildDate))
		fmt.Printf("  %s       %s\n", label.Render("Go:"), value.Render(runtime.Version()))
		fmt.Printf("  %s %s/%s\n", label.Render("Platform:"), value.Render(runtime.GOOS), value.Render(runtime.GOARCH))
		fmt.Println()
	},
}
