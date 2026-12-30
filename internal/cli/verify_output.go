package cli

import (
	"cmp"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/EnzoCaetano015/Archbase/internal/diagnostics"
	"github.com/spf13/cobra"
)

func describeFinding(f diagnostics.Finding) string {
	location := f.Evidence.Path
	if f.Evidence.Line > 0 {
		location += fmt.Sprintf(":%d", f.Evidence.Line)
	}
	return fmt.Sprintf("%s [%s] %s / %s · %s · expected %s · actual %s", location, f.Severity, f.RuleID, f.CheckID, f.Kind, f.Evidence.Expected, f.Evidence.Actual)
}

func printIssues(out io.Writer, problems []diagnostics.AuditError, unassessed []diagnostics.Unassessed) {
	for _, problem := range problems {
		fmt.Fprintf(out, "[error] %s · %s (%s)\n", problem.Path, problem.Message, problem.Code)
	}
	for _, skip := range unassessed {
		fmt.Fprintf(out, "[unassessed] %s · %s %s · %s\n", skip.Path, skip.RuleID, skip.CheckID, skip.Reason)
	}
}

func printVerification(cmd *cobra.Command, root string, v diagnostics.Verification, list bool) error {
	var b strings.Builder
	rich := richCommand(cmd)
	theme := newTheme(rich && os.Getenv("NO_COLOR") == "")
	project := root
	if absolute, err := filepath.Abs(root); err == nil {
		project = filepath.Base(absolute)
	}
	title := fmt.Sprintf("Archbase verify · %s · %s", safeText(project), v.State)
	fmt.Fprintln(&b, theme.title.Render(title))
	if len(v.ScopePaths) > 0 {
		fmt.Fprintln(&b, "Scopes:", strings.Join(v.ScopePaths, ", "))
	}
	if len(v.Baseline) > 0 {
		ids := make([]string, 0, len(v.Baseline))
		for _, rule := range v.Baseline {
			ids = append(ids, rule.RuleID)
		}
		fmt.Fprintln(&b, "Rules:", strings.Join(ids, ", "))
	}
	m := v.Metrics
	for _, metric := range []struct {
		label string
		value *float64
	}{{"Conformity", m.Conformity}, {"Coverage", m.Coverage}} {
		if metric.value == nil {
			fmt.Fprintf(&b, "%s: not measurable\n", metric.label)
			continue
		}
		fmt.Fprintf(&b, "%s: %.2f%%", metric.label, *metric.value)
		if rich && commandWidth(cmd) >= 42 {
			width := min(32, commandWidth(cmd)-24)
			filled := int(*metric.value * float64(width) / 100)
			fmt.Fprintf(&b, "  %s%s", theme.accent.Render(strings.Repeat("█", filled)), strings.Repeat("░", width-filled))
		}
		fmt.Fprintln(&b)
	}
	fmt.Fprintf(&b, "Files: %d discovered · %d ignored · %d without checks · %d eligible · %d evaluated · %d unevaluated\n", m.Discovered, m.Ignored, m.WithoutChecks, m.Eligible, m.Evaluated, m.Unevaluated)
	fmt.Fprintf(&b, "%d conforming · %d nonconforming · %d violations\n", m.Conforming, m.Nonconforming, m.Violations)
	if zero := v.ZeroDiagnostic(); zero != nil {
		fmt.Fprintln(&b, zero.Message)
		fmt.Fprintln(&b, "Next:", zero.Guidance)
	}
	if change := v.Evolution; change != nil {
		if change.Delta != nil {
			fmt.Fprintf(&b, "Change: %+.2f pp\n", *change.Delta)
		}
		fmt.Fprintf(&b, "%d fixed · %d regressions · %d added · %d removed\n", len(change.Fixed), len(change.Regressions), len(change.Added), len(change.Removed))
		if list {
			for _, name := range change.Fixed {
				fmt.Fprintln(&b, "[fixed]", name)
			}
			for _, name := range change.Regressions {
				fmt.Fprintln(&b, "[regression]", name)
			}
		}
	}
	printIssues(&b, v.Errors, v.Unassessed)
	if list {
		for _, finding := range v.Findings {
			fmt.Fprintln(&b, describeFinding(finding))
		}
	} else if len(v.Findings) > 0 {
		rules, folders := map[string]int{}, map[string]int{}
		for _, f := range v.Findings {
			rules[f.RuleID]++
			folders[path.Dir(f.Evidence.Path)]++
		}
		printRanking(&b, "Rules by violations", rules)
		printRanking(&b, "Folders by violations", folders)
		fmt.Fprintln(&b, "Details: arc verify --list")
		if v.State == "complete" {
			fmt.Fprintln(&b, "Migration: arc migrate plan --target current")
		}
	}
	if v.Debug != nil {
		printDebugReport(&b, v.Debug)
	}
	_, err := io.WriteString(cmd.OutOrStdout(), b.String())
	return err
}

func debugText(s string) string {
	clean := strings.NewReplacer("\r", " ", "\n", " ", "\t", " ").Replace(safeText(s))
	runes := []rune(clean)
	if len(runes) > 240 {
		return string(runes[:240]) + "..."
	}
	return clean
}

func printDebugReport(out *strings.Builder, d *diagnostics.DebugReport) {
	fmt.Fprintln(out, "Debug diagnostics:")
	fmt.Fprintf(out, "Loaded rules: %d · executable checks: %d\n", d.Summary.Rules, d.Summary.Checks)
	for _, rule := range d.Rules {
		fmt.Fprintln(out, "Rule:", debugText(rule.ID))
		if len(rule.Checks) == 0 {
			fmt.Fprintln(out, "  (no executable checks)")
			continue
		}
		for _, check := range rule.Checks {
			fmt.Fprintf(out, "  %s [%s/%s] files=%s value=%s matched=%d\n",
				debugText(check.ID), debugText(check.Kind), debugText(check.Severity), debugText(check.Files), debugText(check.Value), check.Matched)
		}
	}
	for _, scope := range d.Scopes {
		fmt.Fprintf(out, "Scope: %s · pattern %s (%s) · scoped files: %d\n",
			debugText(scope.Path), debugText(scope.Pattern), debugText(scope.Source), scope.Files)
	}
	if len(d.Scopes) == 0 {
		fmt.Fprintln(out, "Scopes: none")
	}
	fmt.Fprintf(out, "Filters: include=%v ignore=%v project-ignore=%d gitignore=%d\n",
		debugText(strings.Join(d.Filters.Include, ",")), debugText(strings.Join(d.Filters.Ignore, ",")),
		len(d.Filters.ProjectIgnore), len(d.Filters.GitIgnore))
	if len(d.Exclusions) > 0 {
		fmt.Fprintln(out, "Exclusions:")
		for _, exclusion := range d.Exclusions {
			fmt.Fprintf(out, "  %s: %d", debugText(exclusion.Reason), exclusion.Count)
			if len(exclusion.Samples) > 0 {
				samples := make([]string, 0, len(exclusion.Samples))
				for _, sample := range exclusion.Samples {
					samples = append(samples, debugText(sample))
				}
				fmt.Fprintf(out, " (e.g. %s)", strings.Join(samples, ", "))
			}
			fmt.Fprintln(out)
		}
	}
	if len(d.Files) > 0 {
		fmt.Fprintln(out, "File reasons:")
		for _, file := range d.Files {
			fmt.Fprintf(out, "  [%s] %s · %s\n", debugText(file.State), debugText(file.Path), debugText(file.Reason))
		}
	}
	budgetState := "within budget"
	if d.Budget.Exhausted {
		budgetState = "exhausted"
	}
	fmt.Fprintf(out, "Budget: entries %d/%d · files %d/%d · bytes %d/%d (%s)\n",
		d.Budget.Used.Entries, d.Budget.Limits.Entries, d.Budget.Used.FilesRead, d.Budget.Limits.Files,
		d.Budget.Used.BytesRead, d.Budget.Limits.TotalBytes, budgetState)
	if len(d.Interruptions) > 0 {
		fmt.Fprintln(out, "Interruptions:")
		for _, interruption := range d.Interruptions {
			fmt.Fprintf(out, "  [%s] %s · %s", debugText(interruption.Reason), debugText(interruption.Path), debugText(interruption.CheckID))
			if interruption.RuleID != "" {
				fmt.Fprintf(out, " (%s)", debugText(interruption.RuleID))
			}
			fmt.Fprintln(out)
		}
	}
	if d.Zero != nil {
		fmt.Fprintf(out, "Zero diagnostic: %s · %s\n", debugText(d.Zero.Reason), debugText(d.Zero.Guidance))
	}
	if d.Truncated {
		fmt.Fprintln(out, "Debug output was truncated.")
	}
}

func printRanking(out io.Writer, label string, counts map[string]int) {
	names := make([]string, 0, len(counts))
	for key := range counts {
		names = append(names, key)
	}
	slices.SortFunc(names, func(a, b string) int {
		if n := cmp.Compare(counts[b], counts[a]); n != 0 {
			return n
		}
		return cmp.Compare(a, b)
	})
	fmt.Fprintln(out, label)
	for _, name := range names[:min(3, len(names))] {
		fmt.Fprintf(out, "  %d  %s\n", counts[name], name)
	}
}
