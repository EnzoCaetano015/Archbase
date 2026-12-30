package diagnostics

import (
	"context"
	"errors"
	"io/fs"
	"slices"

	"github.com/EnzoCaetano015/Archbase/internal/contracts"
)

type Migration struct {
	SchemaVersion int             `json:"schemaVersion"`
	Command       string          `json:"command"`
	Target        string          `json:"target"`
	State         string          `json:"state"`
	Baseline      []Baseline      `json:"baseline"`
	Fingerprint   string          `json:"fingerprint,omitempty"`
	Steps         []MigrationStep `json:"steps"`
	Unassessed    []Unassessed    `json:"unassessed"`
	Errors        []AuditError    `json:"errors"`
	Guidance      string          `json:"guidance,omitempty"`
}

type MigrationStep struct {
	ID         int     `json:"id"`
	DependsOn  []int   `json:"dependsOn"`
	Category   string  `json:"category"`
	Finding    Finding `json:"finding"`
	Action     string  `json:"action"`
	Risk       string  `json:"risk"`
	Checkpoint string  `json:"checkpoint"`
	Validation string  `json:"validation"`
}

func Plan(ctx context.Context, root, version, target string) (Migration, int) {
	options := VerifyOptions{}
	if target == "" {
		if code, location, message := currentWorkspaceProblem(ctx, root); code != "" {
			result := newVerification(version)
			result.fail(code, location, message)
			plan := PlanFromVerification(ctx, result)
			if ctx.Err() != nil {
				return plan, 130
			}
			return plan, result.ExitCode()
		}
		target = "current"
	}
	if target != "current" {
		options.Target = target
	}
	result := Verify(ctx, root, version, options)
	plan := PlanFromVerification(ctx, result)
	if options.Target != "" {
		plan.Target = "local"
	}
	if ctx.Err() != nil {
		return plan, 130
	}
	return plan, result.ExitCode()
}

func currentWorkspaceProblem(ctx context.Context, root string) (code, location, message string) {
	if err := ctx.Err(); err != nil {
		return reason(err), ".", "Could not inspect the current workspace."
	}
	if root == "" {
		root = "."
	}
	reader, err := OpenRoot(ctx, root, DefaultLimits)
	if err != nil {
		return reason(err), ".", "Could not safely open the project root to select the current target."
	}
	defer reader.Close()
	data, err := reader.ReadFile(".archbase/scopes.yaml")
	if errors.Is(err, fs.ErrNotExist) {
		return "missing-workspace", ".archbase/scopes.yaml", "No workspace is configured in this project; configure scopes or pass --target <local project root>."
	}
	if err != nil {
		return reason(err), ".archbase/scopes.yaml", "Could not read the current workspace configuration; pass --target <local project root> if the current workspace is unavailable."
	}
	workspace, err := contracts.LoadWorkspaceBytes(".archbase/scopes.yaml", data)
	if err != nil {
		return reason(err), ".archbase/scopes.yaml", "Could not validate the current workspace configuration; run 'arc doctor' or pass --target <local project root>."
	}
	if len(workspace.Scopes) == 0 {
		return "empty-workspace", ".archbase/scopes.yaml", "The current workspace has no configured scopes; configure scopes or pass --target <local project root>."
	}
	return "", "", ""
}

// PlanFromVerification lets the Cursor adapter plan against a staged
// architecture without re-reading the source tree or applying changes.
func PlanFromVerification(ctx context.Context, result Verification) Migration {
	plan := Migration{SchemaVersion: 1, Command: "migrate plan", Target: "current", Steps: []MigrationStep{}}
	plan.State = result.State
	plan.Baseline = result.Baseline
	plan.Fingerprint = result.Fingerprint
	plan.Unassessed = result.Unassessed
	plan.Errors = result.Errors
	switch {
	case result.State == "not-applicable":
		if zero := result.ZeroDiagnostic(); zero != nil {
			plan.Guidance = zero.Message + " " + zero.Guidance
		} else {
			plan.Guidance = "Verification is not applicable; run 'arc verify --debug' to inspect scopes, rules and executable checks before planning a migration."
		}
	case result.State == "partial":
		plan.Guidance = "Review the unassessed checks and run 'arc verify --debug' before relying on this plan."
	case result.State == "complete" && len(result.Findings) == 0:
		plan.Guidance = "No violations found for the selected target."
	}
	// Establish required files before changing paths, names or imports.
	findings := slices.Clone(result.Findings)
	slices.SortStableFunc(findings, func(a, b Finding) int {
		return migrationPriority(a.Kind) - migrationPriority(b.Kind)
	})
	previous := map[string]int{}
	for _, finding := range findings {
		if ctx.Err() != nil {
			plan.State = "partial"
			plan.Unassessed = append(plan.Unassessed, Unassessed{Path: ".", CheckID: "migration", Reason: "cancelled"})
			return plan
		}
		evidence := finding.Evidence
		step := MigrationStep{ID: len(plan.Steps) + 1, DependsOn: []int{}, Finding: finding,
			Checkpoint: "Review the proposed change against the target rule.",
			Validation: "Repeat the audit against the same target and verify that this finding is resolved."}
		if id := previous[evidence.Path]; id != 0 {
			step.DependsOn = append(step.DependsOn, id)
		}
		previous[evidence.Path] = step.ID
		switch finding.Kind {
		case "required-file":
			step.Category = "deterministic"
			step.Action = "Ensure a regular file exists at " + evidence.Expected
			step.Risk = "Check for a conflicting directory and establish the required file contents."
		case "name", "path":
			step.Category = "guidance"
			step.Action = "Choose a destination matching " + evidence.Expected + " and update references."
			step.Risk = "Moving the file may change its active scope or break references."
		case "go-import":
			step.Category = "review"
			step.Action = "Choose an allowed dependency or move the responsibility that requires " + evidence.Actual
			step.Risk = "Review package boundaries, import cycles and behavior before changing the dependency."
		}
		plan.Steps = append(plan.Steps, step)
	}
	return plan
}

func migrationPriority(kind string) int {
	if kind == "required-file" {
		return 0
	}
	if kind == "go-import" {
		return 1
	}
	return 2
}
