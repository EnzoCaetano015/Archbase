package diagnostics

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/EnzoCaetano015/Archbase/internal/contracts"
)

type VerifyOptions struct {
	Options
	File            string
	Files           []string
	Include, Ignore []string
	// Target is a separate, local project root containing the desired architecture.
	Target string
}

type Verification struct {
	SchemaVersion int          `json:"schemaVersion"`
	Command       string       `json:"command"`
	ToolVersion   string       `json:"toolVersion"`
	ProjectRoot   string       `json:"projectRoot"`
	State         string       `json:"state"`
	ScopePaths    []string     `json:"scopes"`
	Baseline      []Baseline   `json:"baseline"`
	Fingerprint   string       `json:"fingerprint,omitempty"`
	Files         []FileResult `json:"files"`
	Findings      []Finding    `json:"findings"`
	Unassessed    []Unassessed `json:"unassessed"`
	Errors        []AuditError `json:"errors"`
	Metrics       Metrics      `json:"metrics"`
	Evolution     *Evolution   `json:"evolution,omitempty"`
}

type Baseline struct {
	RuleID   string `json:"ruleId"`
	Version  string `json:"version"`
	Source   string `json:"source"`
	SHA256   string `json:"sha256"`
	Adoption string `json:"adoption"`
}

type FileResult struct {
	Path  string `json:"path"`
	State string `json:"state"`
}

type Finding struct {
	RuleID   string   `json:"ruleId"`
	CheckID  string   `json:"checkId"`
	Kind     string   `json:"kind"`
	Severity string   `json:"severity"`
	Message  string   `json:"message"`
	Evidence Evidence `json:"evidence"`
}

type Evidence struct {
	Path     string `json:"path"`
	SHA256   string `json:"sha256"`
	Line     int    `json:"line,omitempty"`
	Expected string `json:"expected"`
	Actual   string `json:"actual"`
}

type Unassessed struct {
	RuleID  string `json:"ruleId,omitempty"`
	CheckID string `json:"checkId"`
	Path    string `json:"path"`
	Reason  string `json:"reason"`
}

type AuditError struct {
	Code    string `json:"code"`
	Path    string `json:"path"`
	Message string `json:"message"`
}

type Metrics struct {
	Discovered    int            `json:"discovered"`
	Ignored       int            `json:"ignored"`
	WithoutChecks int            `json:"withoutChecks"`
	Eligible      int            `json:"eligible"`
	Evaluated     int            `json:"evaluated"`
	Unevaluated   int            `json:"unevaluated"`
	Conforming    int            `json:"conforming"`
	Nonconforming int            `json:"nonconforming"`
	Violations    int            `json:"violations"`
	BySeverity    map[string]int `json:"bySeverity"`
	ByCheck       map[string]int `json:"byCheck"`
	Coverage      *float64       `json:"coverage"`
	Conformity    *float64       `json:"conformity"`
}

func percentage(n, d int) *float64 {
	if d == 0 {
		return nil
	}
	value := 100 * float64(n) / float64(d)
	return &value
}

func measure(files []FileResult, findings []Finding) Metrics {
	m := Metrics{Discovered: len(files), Violations: len(findings), BySeverity: map[string]int{}, ByCheck: map[string]int{}}
	for _, file := range files {
		switch file.State {
		case "ignored":
			m.Ignored++
		case "no-checks":
			m.WithoutChecks++
		case "unevaluated":
			m.Unevaluated++
		case "conforming":
			m.Conforming++
		case "nonconforming":
			m.Nonconforming++
		}
	}
	m.Evaluated = m.Conforming + m.Nonconforming
	m.Eligible = m.Evaluated + m.Unevaluated
	m.Coverage = percentage(m.Evaluated, m.Discovered-m.Ignored)
	m.Conformity = percentage(m.Conforming, m.Evaluated)
	for _, f := range findings {
		m.ByCheck[f.RuleID+"/"+f.CheckID]++
		m.BySeverity[f.Severity]++
	}
	return m
}

func newVerification(version string) Verification {
	if version == "" {
		version = "dev"
	}
	return Verification{SchemaVersion: 1, Command: "verify", ToolVersion: version, ProjectRoot: ".", State: "not-applicable",
		ScopePaths: []string{}, Baseline: []Baseline{}, Files: []FileResult{}, Findings: []Finding{}, Unassessed: []Unassessed{}, Errors: []AuditError{}}
}

func (v *Verification) fail(code, name, message string) {
	if !safeName(name) || excluded(name) {
		name = "."
	}
	v.Errors = append(v.Errors, AuditError{code, name, message})
	v.State = "error"
}

func (v *Verification) skip(name, id, why string) {
	if !safeName(name) || excluded(name) {
		name = "."
	}
	v.Unassessed = append(v.Unassessed, Unassessed{Path: name, CheckID: id, Reason: why})
}

func (v *Verification) finish() {
	slices.SortFunc(v.Files, func(a, b FileResult) int { return cmp.Compare(a.Path, b.Path) })
	slices.SortFunc(v.Findings, func(a, b Finding) int {
		if n := cmp.Compare(a.Evidence.Path, b.Evidence.Path); n != 0 {
			return n
		}
		if n := cmp.Compare(a.CheckID, b.CheckID); n != 0 {
			return n
		}
		if n := cmp.Compare(a.Evidence.Line, b.Evidence.Line); n != 0 {
			return n
		}
		return cmp.Compare(a.RuleID, b.RuleID)
	})
	slices.SortFunc(v.Unassessed, func(a, b Unassessed) int {
		if n := cmp.Compare(a.Path, b.Path); n != 0 {
			return n
		}
		if n := cmp.Compare(a.CheckID, b.CheckID); n != 0 {
			return n
		}
		return cmp.Compare(a.RuleID, b.RuleID)
	})
	v.Metrics = measure(v.Files, v.Findings)
	if v.State == "error" {
		return
	}
	if len(v.Unassessed) > 0 {
		v.State = "partial"
	} else if v.Metrics.Evaluated > 0 || len(v.Findings) > 0 {
		v.State = "complete"
	}
}

func (v Verification) ExitCode() int {
	for _, issue := range v.Errors {
		if issue.Code == "cancelled" {
			return 130
		}
	}
	for _, issue := range v.Unassessed {
		if issue.Reason == "cancelled" {
			return 130
		}
	}
	if v.State == "error" {
		return 2
	}
	if v.State == "partial" {
		return 3
	}
	if len(v.Findings) > 0 {
		return 1
	}
	return 0
}

func (v *Verification) violation(ruleID string, check contracts.RuleCheck, evidence Evidence) {
	v.Findings = append(v.Findings, Finding{RuleID: ruleID, CheckID: check.ID, Kind: check.Kind, Severity: check.Severity,
		Message: fmt.Sprintf("%s check failed for %s", check.Kind, evidence.Path), Evidence: evidence})
}
