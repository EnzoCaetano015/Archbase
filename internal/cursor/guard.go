package cursor

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/EnzoCaetano015/Archbase/internal/diagnostics"
)

const guardStart = "# >>> Archbase Cursor pre-push >>>\n"
const guardEnd = "# <<< Archbase Cursor pre-push <<<\n"
const shellHeader = "#!/bin/sh\n"

func guardBlock(binary string) string {
	quoted := "'" + strings.ReplaceAll(filepath.ToSlash(binary), "'", "'\\''") + "'"
	return guardStart + `if [ "${ARCHBASE_SKIP_VERIFY:-}" = "1" ]; then
  echo "Archbase: skipping verification for this push." >&2
else
  printf '%s\n' "Archbase: verifying architecture before push." >&2
  if ` + quoted + ` verify --project-root . --plain --no-history </dev/null >&2; then
    :
  else
    echo "Archbase: push blocked. Review the report above or use verify_architecture in Cursor. To proceed once, set ARCHBASE_SKIP_VERIFY=1 for this push." >&2
    exit 1
  fi
fi
` + guardEnd
}

// Git resolves core.hooksPath and worktree layouts. Only the hook inside the
// selected project can be modified. No command is assembled from user input.
func (p *Project) hookPath(ctx context.Context) (string, error) {
	command := exec.CommandContext(ctx, "git", "rev-parse", "--git-path", "hooks")
	command.Dir = p.root
	command.Env = append(os.Environ(), "GIT_CEILING_DIRECTORIES="+filepath.Dir(p.root))
	data, err := command.Output()
	if err != nil {
		return "", errors.New("select a Git repository root with Git available")
	}
	dir := strings.TrimSuffix(strings.TrimSuffix(string(data), "\n"), "\r")
	if dir == "" || strings.ContainsAny(dir, "\n\r") {
		return "", diagnostics.ErrBoundary
	}
	if !filepath.IsAbs(dir) {
		for _, part := range strings.Split(filepath.ToSlash(dir), "/") {
			if part == ".." {
				return "", diagnostics.ErrBoundary
			}
		}
		dir = filepath.Join(p.root, dir)
	}
	relative, err := filepath.Rel(p.root, filepath.Join(dir, "pre-push"))
	if err != nil || !fs.ValidPath(filepath.ToSlash(relative)) {
		return "", errors.New("hooksPath must be inside the selected project")
	}
	name := filepath.ToSlash(relative)
	if name != ".git/hooks/pre-push" && !diagnostics.ProjectPath(name) {
		return "", diagnostics.ErrBoundary
	}
	return name, nil
}

func (p *Project) guardPlan(ctx context.Context, action string) (plan, error) {
	name, err := p.hookPath(ctx)
	if err != nil {
		return plan{}, err
	}
	reader, err := diagnostics.OpenRoot(ctx, p.root, diagnostics.DefaultLimits)
	if err != nil {
		return plan{}, err
	}
	defer reader.Close()
	old, err := reader.ReadFile(name)
	exists := err == nil
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return plan{}, err
	}
	original := string(old)
	start, end := strings.Index(original, guardStart), strings.Index(original, guardEnd)
	if strings.Count(original, guardStart) > 1 || strings.Count(original, guardEnd) > 1 || (start < 0) != (end < 0) || end < start {
		return plan{}, errors.New("ambiguous managed pre-push block")
	}
	before, after := snapshot{}, snapshot{}
	if exists {
		before[name] = old
	}
	if action == "remove_guard" {
		if start < 0 {
			return plan{}, errors.New("no managed pre-push guard")
		}
		if start != strings.Index(original, "\n")+1 || !strings.HasPrefix(original, "#!") {
			return plan{}, errors.New("unexpected pre-push marker location")
		}
		remaining := original[:start] + original[end+len(guardEnd):]
		if remaining != shellHeader {
			after[name] = []byte(remaining)
		}
	} else {
		if start >= 0 {
			return plan{}, errors.New("guard already installed")
		}
		header := shellHeader
		body := ""
		if exists {
			line, rest, ok := strings.Cut(original, "\n")
			if !ok || (line != "#!/bin/sh" && line != "#!/bin/bash" && line != "#!/usr/bin/env bash" && line != "#!/usr/bin/env sh") {
				return plan{}, errors.New("existing pre-push must be a supported shell script; preserve it and configure the guard manually")
			}
			header, body = line+"\n", rest
		}
		binary, err := os.Executable()
		if err != nil || strings.ContainsAny(binary, "\r\n") {
			return plan{}, errors.New("cannot locate the local runtime")
		}
		after[name] = []byte(header + guardBlock(binary) + body)
	}
	if err = reader.Verify(); err != nil {
		return plan{}, err
	}
	return compare(before, after)
}
