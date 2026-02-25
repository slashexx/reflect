package cli

import (
	"fmt"
	"os"

	"github.com/slashexx/reflect/internal/capture"
	"github.com/slashexx/reflect/internal/generate"
	"github.com/slashexx/reflect/internal/ui"
	"github.com/spf13/cobra"
)

var (
	genInput  string
	genOutput string
	genDedup  bool
)

var generateCmd = &cobra.Command{
	Use:     "generate",
	Aliases: []string{"gen"},
	Short:   "Generate .rf test files from recordings",
	Long:    "Process a recorded session and generate .rf test files with assertions.",
	RunE:    runGenerate,
}

func init() {
	generateCmd.Flags().StringVarP(&genInput, "input", "i", "", "path to session directory")
	generateCmd.Flags().StringVarP(&genOutput, "output", "o", "./tests", "output directory for generated files")
	generateCmd.Flags().BoolVar(&genDedup, "dedup", true, "deduplicate similar requests")
	generateCmd.MarkFlagRequired("input")
}

func runGenerate(cmd *cobra.Command, args []string) error {
	// Load session
	session, err := capture.LoadSession(genInput)
	if err != nil {
		return fmt.Errorf("loading session: %w", err)
	}

	if len(session.Interactions) == 0 {
		fmt.Println(ui.WarnBadge.Render(" NO DATA "))
		fmt.Println(ui.MutedStyle.Render("  Session has no recorded interactions."))
		return nil
	}

	// Create output directory
	if err := os.MkdirAll(genOutput, 0o755); err != nil {
		return fmt.Errorf("creating output directory: %w", err)
	}

	// Generate
	result, err := generate.Generate(session, genOutput, genDedup)
	if err != nil {
		return fmt.Errorf("generating tests: %w", err)
	}

	// Print summary
	fmt.Println()
	fmt.Println(ui.SuccessBadge.Render(" GENERATED "))
	fmt.Println()
	fmt.Printf("  Test files: %d\n", result.TestFiles)
	fmt.Printf("  Test cases: %d\n", result.TestCases)
	fmt.Printf("  Output:     %s\n", result.OutputDir)
	if genDedup {
		fmt.Println(ui.MutedStyle.Render("  (deduplication enabled)"))
	}
	fmt.Println()
	fmt.Println(ui.MutedStyle.Render(fmt.Sprintf("  Run `reflect replay --tests %s --target <url>` to execute tests.", genOutput)))
	fmt.Println()

	return nil
}
