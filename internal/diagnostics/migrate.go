package diagnostics

import (
	"context"
	"slices"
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
	if target != "" && target != "current" {
		options.Target = target
	}
	var result Verification
	if target == "" {
		result = newVerification(version)
		result.fail("missing-target", ".", "Select --target current or --target <local project root>")
	} else {
		result = Verify(ctx, root, version, options)
	}
	plan := PlanFromVerification(ctx, result)
	if options.Target != "" {
		plan.Target = "local"
	}
	if ctx.Err() != nil {
		return plan, 130
	}
	return plan, result.ExitCode()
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
		plan.Guidance = "Configure a target with applicable scopes and executable checks before planning a migration."
	case result.State == "partial":
		plan.Guidance = "Review the unassessed checks before relying on this plan."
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
