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
	Debug           bool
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
	Debug         *DebugReport `json:"debug,omitempty"`

	debug        *DebugReport
	debugEnabled bool
	zero         *ZeroDiagnostic
}

type DebugReport struct {
	Rules         []DebugRule         `json:"rules"`
	Scopes        []DebugScope        `json:"scopes"`
	Filters       DebugFilters        `json:"filters"`
	Summary       DebugSummary        `json:"summary"`
	Exclusions    []DebugExclusion    `json:"exclusions"`
	Files         []DebugFile         `json:"files"`
	Budget        DebugBudget         `json:"budget"`
	Interruptions []DebugInterruption `json:"interruptions"`
	Zero          *ZeroDiagnostic     `json:"zero,omitempty"`
	Truncated     bool                `json:"truncated,omitempty"`
}

type DebugRule struct {
	ID     string       `json:"id"`
	Checks []DebugCheck `json:"checks"`
}

type DebugCheck struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Severity string `json:"severity"`
	Files    string `json:"files"`
	Value    string `json:"value"`
	Matched  int    `json:"matched"`
}

type DebugScope struct {
	Path    string `json:"path"`
	Pattern string `json:"pattern"`
	Source  string `json:"source"`
	Files   int    `json:"files"`
}

type DebugFilters struct {
	Include       []string `json:"include"`
	Ignore        []string `json:"ignore"`
	ProjectIgnore []string `json:"projectIgnore"`
	GitIgnore     []string `json:"gitIgnore"`
}

type DebugSummary struct {
	Rules             int `json:"rules"`
	Checks            int `json:"checks"`
	ScopedFiles       int `json:"scopedFiles"`
	RuleMatchedFiles  int `json:"ruleMatchedFiles"`
	CheckMatchedFiles int `json:"checkMatchedFiles"`
}

type DebugExclusion struct {
	Reason  string   `json:"reason"`
	Count   int      `json:"count"`
	Samples []string `json:"samples"`
}

type DebugFile struct {
	Path   string `json:"path"`
	State  string `json:"state"`
	Reason string `json:"reason"`
}

type DebugInterruption struct {
	RuleID  string `json:"ruleId,omitempty"`
	CheckID string `json:"checkId"`
	Path    string `json:"path"`
	Reason  string `json:"reason"`
}

type DebugBudget struct {
	Limits    DebugLimits `json:"limits"`
	Used      DebugUsage  `json:"used"`
	Exhausted bool        `json:"exhausted"`
}

type DebugLimits struct {
	Entries    int   `json:"entries"`
	Files      int   `json:"files"`
	FileBytes  int64 `json:"fileBytes"`
	TotalBytes int64 `json:"totalBytes"`
}

type DebugUsage struct {
	Entries   int   `json:"entries"`
	FilesRead int   `json:"filesRead"`
	BytesRead int64 `json:"bytesRead"`
}

type ZeroDiagnostic struct {
	Reason   string `json:"reason"`
	Message  string `json:"message"`
	Guidance string `json:"guidance"`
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
		ScopePaths: []string{}, Baseline: []Baseline{}, Files: []FileResult{}, Findings: []Finding{}, Unassessed: []Unassessed{}, Errors: []AuditError{},
		debug: &DebugReport{
			Rules: []DebugRule{}, Scopes: []DebugScope{}, Exclusions: []DebugExclusion{}, Files: []DebugFile{}, Interruptions: []DebugInterruption{},
			Filters: DebugFilters{Include: []string{}, Ignore: []string{}, ProjectIgnore: []string{}, GitIgnore: []string{}},
		}}
}

const (
	debugSampleLimit       = 20
	debugInterruptionLimit = 20
	debugPatternLimit      = 50
	debugCollectionLimit   = 100
	debugTextLimit         = 240
)

func debugBoundText(value string) string {
	runes := []rune(value)
	if len(runes) <= debugTextLimit {
		return value
	}
	return string(runes[:debugTextLimit]) + "..."
}

func (v *Verification) addExclusion(reason, name string) {
	if v.debug == nil || reason == "" {
		return
	}
	if v.debug.Exclusions == nil {
		v.debug.Exclusions = []DebugExclusion{}
	}
	for i := range v.debug.Exclusions {
		if v.debug.Exclusions[i].Reason == reason {
			v.debug.Exclusions[i].Count++
			if reason != "sensitive-path" && safeName(name) && name != "." && len(v.debug.Exclusions[i].Samples) < 3 && !slices.Contains(v.debug.Exclusions[i].Samples, name) {
				v.debug.Exclusions[i].Samples = append(v.debug.Exclusions[i].Samples, name)
			}
			return
		}
	}
	v.debug.Exclusions = append(v.debug.Exclusions, DebugExclusion{Reason: reason, Count: 1, Samples: []string{}})
	if reason != "sensitive-path" && safeName(name) && name != "." {
		v.debug.Exclusions[len(v.debug.Exclusions)-1].Samples = append(v.debug.Exclusions[len(v.debug.Exclusions)-1].Samples, name)
	}
}

func (v *Verification) addDebugFile(name, state, reason string) {
	if v.debug == nil || name == "" || reason == "" {
		return
	}
	if len(v.debug.Files) >= debugSampleLimit {
		v.debug.Truncated = true
		return
	}
	v.debug.Files = append(v.debug.Files, DebugFile{Path: name, State: state, Reason: reason})
}

func (v *Verification) addIgnorePatterns(patterns []ignorePattern) {
	if v.debug == nil {
		return
	}
	for _, pattern := range patterns {
		target := &v.debug.Filters.GitIgnore
		if pattern.source == "project-ignore" {
			target = &v.debug.Filters.ProjectIgnore
		}
		if len(*target) >= debugPatternLimit {
			v.debug.Truncated = true
			continue
		}
		*target = append(*target, debugBoundText(pattern.raw))
	}
}

func (v *Verification) finalizeDebug() {
	if v.debug == nil {
		return
	}
	slices.SortFunc(v.debug.Exclusions, func(a, b DebugExclusion) int {
		if n := cmp.Compare(b.Count, a.Count); n != 0 {
			return n
		}
		return cmp.Compare(a.Reason, b.Reason)
	})
	for i := range v.debug.Exclusions {
		slices.Sort(v.debug.Exclusions[i].Samples)
	}
	if v.debug.Budget.Limits.Entries == 0 && v.debug.Budget.Limits.Files > 0 {
		v.debug.Budget.Limits.Entries = v.debug.Budget.Limits.Files
	}
	for _, skip := range v.Unassessed {
		if skip.Reason == "read-budget-exhausted" {
			v.debug.Budget.Exhausted = true
		}
	}
	if len(v.debug.Rules) > debugCollectionLimit {
		v.debug.Rules = v.debug.Rules[:debugCollectionLimit]
		v.debug.Truncated = true
	}
	for i := range v.debug.Rules {
		if len(v.debug.Rules[i].Checks) > debugCollectionLimit {
			v.debug.Rules[i].Checks = v.debug.Rules[i].Checks[:debugCollectionLimit]
			v.debug.Truncated = true
		}
	}
	if len(v.debug.Scopes) > debugCollectionLimit {
		v.debug.Scopes = v.debug.Scopes[:debugCollectionLimit]
		v.debug.Truncated = true
	}
	for _, skip := range v.Unassessed {
		if len(v.debug.Interruptions) >= debugInterruptionLimit {
			v.debug.Truncated = true
			break
		}
		v.debug.Interruptions = append(v.debug.Interruptions, DebugInterruption{
			RuleID: skip.RuleID, CheckID: skip.CheckID, Path: skip.Path, Reason: skip.Reason,
		})
	}
	if v.debug.Budget.Used.Entries >= v.debug.Budget.Limits.Entries && v.debug.Budget.Limits.Entries > 0 ||
		v.debug.Budget.Used.FilesRead >= v.debug.Budget.Limits.Files && v.debug.Budget.Limits.Files > 0 ||
		v.debug.Budget.Used.BytesRead >= v.debug.Budget.Limits.TotalBytes && v.debug.Budget.Limits.TotalBytes > 0 {
		v.debug.Budget.Exhausted = true
	}
	v.zero = v.computeZero()
	v.debug.Zero = v.zero
	if v.debugEnabled {
		v.Debug = v.debug
	}
}

func (v Verification) ZeroDiagnostic() *ZeroDiagnostic {
	if v.zero == nil {
		return nil
	}
	copy := *v.zero
	return &copy
}

func (v *Verification) computeZero() *ZeroDiagnostic {
	if v.State == "error" || v.Metrics.Evaluated != 0 {
		return nil
	}
	summary := DebugSummary{}
	if v.debug != nil {
		summary = v.debug.Summary
	}
	switch {
	case len(v.Unassessed) > 0 && v.Metrics.Evaluated == 0:
		return &ZeroDiagnostic{Reason: "read-failures", Message: "No files were evaluated because reads were blocked or interrupted; this is not a conformity result.", Guidance: "Review the read failures and budget summary with 'arc verify --debug'."}
	case len(v.ScopePaths) == 0:
		return &ZeroDiagnostic{Reason: "no-scopes", Message: "No workspace scopes are configured; this is not a conformity result.", Guidance: "Configure .archbase/scopes.yaml and run 'arc verify --debug' to inspect effective scopes."}
	case summary.Checks == 0:
		if summary.Rules == 0 {
			return &ZeroDiagnostic{Reason: "no-executable-checks", Message: "No executable checks were loaded; this is not a conformity result.", Guidance: "Install or configure managed rules with executable checks, or run 'arc verify --debug' to inspect scopes and loaded rules."}
		}
		return &ZeroDiagnostic{Reason: "no-executable-checks", Message: "The loaded rules define no executable checks; this is not a conformity result.", Guidance: "Add checks to managed rules, or run 'arc verify --debug' to inspect loaded rules and scopes."}
	case v.Metrics.Discovered == 0:
		return &ZeroDiagnostic{Reason: "no-files", Message: "No project files were discovered; this is not a conformity result.", Guidance: "Confirm the project root contains files and review ignores with 'arc verify --debug'."}
	case v.Metrics.Discovered == v.Metrics.Ignored:
		return &ZeroDiagnostic{Reason: "all-excluded", Message: "All discovered candidates were excluded before evaluation; this is not a conformity result.", Guidance: "Review exclusion reasons with 'arc verify --debug' and adjust project ignores or filters."}
	case summary.ScopedFiles == 0:
		return &ZeroDiagnostic{Reason: "no-scoped-files", Message: "No discovered files fall under a configured workspace scope; this is not a conformity result.", Guidance: "Review scope paths with 'arc verify --debug'."}
	case summary.RuleMatchedFiles == 0:
		return &ZeroDiagnostic{Reason: "no-applicable-checks", Message: "Executable checks exist, but none apply to the active scope patterns or rule paths; this is not a conformity result.", Guidance: "Review rule scope bindings and active patterns with 'arc verify --debug'."}
	case summary.CheckMatchedFiles == 0:
		return &ZeroDiagnostic{Reason: "no-matching-files", Message: "Executable checks apply, but no discovered files match their file globs; this is not a conformity result.", Guidance: "Review check file globs and normalized relative paths with 'arc verify --debug'."}
	default:
		return &ZeroDiagnostic{Reason: "no-eligible-files", Message: "No files were eligible for evaluation; this is not a conformity result.", Guidance: "Run 'arc verify --debug' to inspect scope, rule and check coverage."}
	}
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
	if v.State != "error" {
		if len(v.Unassessed) > 0 {
			v.State = "partial"
		} else if v.Metrics.Evaluated > 0 || len(v.Findings) > 0 {
			v.State = "complete"
		}
	}
	v.finalizeDebug()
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
