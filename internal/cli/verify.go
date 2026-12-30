package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/EnzoCaetano015/Archbase/internal/diagnostics"
	"github.com/spf13/cobra"
)

func newVerifyCommand(registry *RegistryOptions, version string) *cobra.Command {
	var list, history, noHistory, jsonOutput, debug bool
	var options diagnostics.VerifyOptions
	cmd := &cobra.Command{Use: "verify", Short: "Verify project architecture offline", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := signal.NotifyContext(cmd.Context(), os.Interrupt)
			defer cancel()
			root := registry.ProjectRoot
			if root == "" {
				root = "."
			}
			options.File = filepath.ToSlash(options.File)
			if cmd.Flags().Changed("file") && options.File == "" {
				return fmt.Errorf("--file requires a path")
			}
			if history && (list || options.File != "" || len(options.Include) > 0 || len(options.Ignore) > 0 || noHistory || debug) {
				return fmt.Errorf("--history reads previous scans and cannot be combined with scan options")
			}
			options.Debug = debug
			stop := func() {}
			if !jsonOutput {
				stop = startProgress(cmd, "Verifying architecture…")
			}
			defer stop()
			if history {
				records, warnings, err := diagnostics.History(ctx, root, nil)
				stop()
				printHistoryWarnings(cmd, warnings)
				if ctx.Err() != nil {
					return diagnosticExit{130}
				}
				if err != nil {
					return fmt.Errorf("could not read verification history: %w", err)
				}
				if jsonOutput {
					return json.NewEncoder(cmd.OutOrStdout()).Encode(records)
				}
				return printHistory(cmd, records)
			}
			result := diagnostics.Verify(ctx, root, version, options)
			if !noHistory && options.File == "" && result.State == "complete" {
				_, warnings, err := diagnostics.History(ctx, root, &result)
				if err != nil {
					warnings = append(warnings, "Could not save verification history: "+err.Error())
				}
				stop()
				printHistoryWarnings(cmd, warnings)
			} else {
				stop()
			}
			if jsonOutput {
				if err := json.NewEncoder(cmd.OutOrStdout()).Encode(result); err != nil {
					return err
				}
			} else if err := printVerification(cmd, root, result, list || options.File != ""); err != nil {
				return err
			}
			if ctx.Err() != nil {
				return diagnosticExit{130}
			}
			if code := result.ExitCode(); code != 0 {
				return diagnosticExit{code}
			}
			return nil
		}}
	flags := cmd.Flags()
	flags.BoolVar(&list, "list", false, "show files and individual violations")
	flags.StringVar(&options.File, "file", "", "check one project-relative file")
	flags.StringSliceVar(&options.Include, "include", nil, "include matching project-relative globs")
	flags.StringSliceVar(&options.Ignore, "ignore", nil, "exclude matching project-relative globs")
	flags.BoolVar(&noHistory, "no-history", false, "skip local history and comparisons")
	flags.BoolVar(&history, "history", false, "read local verification history")
	flags.BoolVar(&debug, "debug", false, "explain loaded rules, scopes, globs, exclusions and budgets")
	flags.BoolVar(&jsonOutput, "json", false, "emit structured JSON")
	return cmd
}

func printHistoryWarnings(cmd *cobra.Command, warnings []string) {
	for _, warning := range warnings {
		fmt.Fprintln(cmd.ErrOrStderr(), "Warning:", safeText(warning))
	}
}

func printHistory(cmd *cobra.Command, records []diagnostics.Snapshot) error {
	out := cmd.OutOrStdout()
	if len(records) == 0 {
		_, err := fmt.Fprintln(out, "No verification history.")
		return err
	}
	previous := ""
	for _, record := range records {
		if previous != "" && previous != record.Fingerprint {
			fmt.Fprintln(out, "Verification criteria changed.")
		}
		previous = record.Fingerprint
		_, err := fmt.Fprintf(out, "%s  %d files  %d violations  baseline %s\n", record.Timestamp.Format(time.RFC3339Nano), len(record.Files), record.Violations, record.Fingerprint[:12])
		if err != nil {
			return err
		}
	}
	return nil
}

func newMigrateCommand(registry *RegistryOptions, version string) *cobra.Command {
	command := &cobra.Command{Use: "migrate", Short: "Plan an architecture migration", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() }}
	var jsonOutput bool
	var target string
	plan := &cobra.Command{Use: "plan", Short: "Propose migration steps without modifying the project (default target: current)", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := signal.NotifyContext(cmd.Context(), os.Interrupt)
			defer cancel()
			stop := func() {}
			if !jsonOutput {
				stop = startProgress(cmd, "Planning migration…")
			}
			defer stop()
			result, code := diagnostics.Plan(ctx, registry.ProjectRoot, version, target)
			stop()
			out := cmd.OutOrStdout()
			if jsonOutput {
				if err := json.NewEncoder(out).Encode(result); err != nil {
					return err
				}
			} else {
				displayTarget := target
				if displayTarget == "" {
					displayTarget = result.Target
				}
				fmt.Fprintf(out, "Archbase migration · %s · target %s\n", result.State, safeText(displayTarget))
				if result.Guidance != "" {
					fmt.Fprintln(out, result.Guidance)
				}
				printIssues(out, result.Errors, result.Unassessed)
				for _, step := range result.Steps {
					fmt.Fprintf(out, "\n%d. [%s] %s\n", step.ID, step.Category, describeFinding(step.Finding))
					if len(step.DependsOn) > 0 {
						fmt.Fprintf(out, "   Depends on %v\n", step.DependsOn)
					}
					fmt.Fprintf(out, "   %s\n   Risk: %s\n   %s\n   %s\n", step.Action, step.Risk, step.Checkpoint, step.Validation)
				}
			}
			if code != 0 {
				return diagnosticExit{code}
			}
			return nil
		}}
	plan.Flags().StringVar(&target, "target", "", "current (default) or a local project root containing the target architecture")
	plan.Flags().BoolVar(&jsonOutput, "json", false, "emit the structured migration plan")
	command.AddCommand(plan)
	return command
}
