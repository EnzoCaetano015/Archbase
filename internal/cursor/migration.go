package cursor

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/EnzoCaetano015/Archbase/internal/diagnostics"
)

func (p *Project) migration(ctx context.Context, input migrationInput) (migrationResult, error) {
	current := diagnostics.Verify(ctx, p.root, p.version, diagnostics.VerifyOptions{})
	target := current
	targetName := "current"
	switch {
	case input.Target != "":
		if input.Pattern != "" || input.Rule != "" || input.Scope != "" || !diagnostics.ProjectPath(input.Target) {
			return migrationResult{}, errors.New("select a single project-relative target")
		}
		target = diagnostics.Verify(ctx, p.root, p.version, diagnostics.VerifyOptions{Target: filepath.Join(p.root, filepath.FromSlash(input.Target))})
		targetName = "local"
	case input.Pattern != "":
		if input.Scope != "" && input.Scope != "." && !diagnostics.ProjectPath(input.Scope) {
			return migrationResult{}, diagnostics.ErrBoundary
		}
		dir, err := os.MkdirTemp("", "archbase-target-*")
		if err != nil {
			return migrationResult{}, err
		}
		defer os.RemoveAll(dir)
		op := operation{Action: "setup", Pattern: input.Pattern, Rule: input.Rule, Scope: input.Scope}
		if op.Rule == "" {
			op.Action = "install_pattern"
		}
		if err = p.manage(ctx, dir, op); err != nil {
			return migrationResult{}, err
		}
		target = diagnostics.Verify(ctx, p.root, p.version, diagnostics.VerifyOptions{Target: dir})
		targetName = "catalog"
	case input.Rule != "" || input.Scope != "":
		return migrationResult{}, errors.New("select the target pattern")
	}
	plan := diagnostics.PlanFromVerification(ctx, target)
	plan.Target = targetName
	result := migrationResult{Current: current, Target: plan, TargetMetrics: target.Metrics, TargetScopes: target.ScopePaths}
	if current.State == "complete" && target.State == "complete" {
		result.Introduced = difference(target.Findings, current.Findings)
		result.Resolved = difference(current.Findings, target.Findings)
	}
	return result, nil
}

func difference(a, b []diagnostics.Finding) []diagnostics.Finding {
	known := make(map[diagnostics.Finding]bool, len(b))
	for _, finding := range b {
		known[finding] = true
	}
	result := []diagnostics.Finding{}
	for _, finding := range a {
		if !known[finding] {
			result = append(result, finding)
		}
	}
	return result
}
