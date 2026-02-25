package cli

import (
	"fmt"
	"strconv"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/slashexx/reflect/internal/ui"
)

// RecordConfig holds all configuration for a recording session.
type RecordConfig struct {
	RunCommand  string
	StopCommand string
	AppPort     int
	PortEnv     string
	SessionName string
}

// promptRecordConfig shows an interactive form to collect recording configuration.
func promptRecordConfig() (*RecordConfig, error) {
	var (
		runCmd      string
		appPortStr  string
		portEnv     string
		sessionName string
		stopCmd     string
	)

	theme := huh.ThemeCharm()
	theme.Focused.Title = theme.Focused.Title.Foreground(lipgloss.Color(string(ui.Primary)))
	theme.Focused.Base = theme.Focused.Base.BorderForeground(lipgloss.Color(string(ui.Secondary)))

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Command to start your app").
				Placeholder("docker compose up -d --build --wait").
				Value(&runCmd).
				Validate(func(s string) error {
					if s == "" {
						return fmt.Errorf("start command is required")
					}
					return nil
				}),

			huh.NewInput().
				Title("What port does your app run on?").
				Placeholder("8080").
				Value(&appPortStr).
				Validate(func(s string) error {
					if s == "" {
						return nil // default applied later
					}
					p, err := strconv.Atoi(s)
					if err != nil || p < 1 || p > 65535 {
						return fmt.Errorf("enter a valid port (1-65535)")
					}
					return nil
				}),

			huh.NewInput().
				Title("Session name").
				Description("Leave empty to auto-generate").
				Placeholder("my-session").
				Value(&sessionName),
		),

		huh.NewGroup(
			huh.NewInput().
				Title("Port env variable").
				Description("Env var that controls your app's listen port").
				Placeholder("PORT").
				Value(&portEnv),

			huh.NewInput().
				Title("Command to stop your app").
				Description("Optional — runs after recording stops").
				Placeholder("docker compose down -v").
				Value(&stopCmd),
		),
	).WithTheme(theme)

	if err := form.Run(); err != nil {
		return nil, err
	}

	// Apply defaults
	appPort := 8080
	if appPortStr != "" {
		appPort, _ = strconv.Atoi(appPortStr)
	}
	if portEnv == "" {
		portEnv = "PORT"
	}

	return &RecordConfig{
		RunCommand:  runCmd,
		StopCommand: stopCmd,
		AppPort:     appPort,
		PortEnv:     portEnv,
		SessionName: sessionName,
	}, nil
}
