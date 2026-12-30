package diagnostics

import (
	"bytes"
	"context"
	"errors"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/EnzoCaetano015/Archbase/internal/workspace"
	"github.com/bmatcuk/doublestar/v4"
)

func Verify(ctx context.Context, root, version string, options VerifyOptions) (result Verification) {
	result = newVerification(version)
	result.debugEnabled = options.Debug
	defer result.finish()
	if root == "" {
		root = "."
	}
	if options.Open == nil {
		options.Open = OpenRoot
	}
	if options.Limits.Files <= 0 {
		entries := options.Limits.Entries
		options.Limits = DefaultLimits
		if entries > 0 {
			options.Limits.Entries = entries
		}
	}
	if result.debug != nil {
		result.debug.Budget = DebugBudget{Limits: DebugLimits{
			Entries: options.Limits.entryLimit(), Files: options.Limits.Files,
			FileBytes: options.Limits.FileBytes, TotalBytes: options.Limits.TotalBytes,
		}}
	}
	files := slices.Clone(options.Files)
	if options.File != "" {
		files = append(files, options.File)
	}
	slices.Sort(files)
	files = slices.Compact(files)
	for _, name := range files {
		if !safeName(name) || name == "." {
			result.fail("invalid-file", ".", "Select a project-relative file without traversal")
			return
		}
	}
	if options.Target != "" {
		if strings.HasPrefix(options.Target, "//") || strings.HasPrefix(options.Target, "\\\\") {
			result.fail("invalid-target", ".", "Select a local architecture root")
			return
		}
		for _, component := range strings.FieldsFunc(options.Target, func(r rune) bool { return r == '/' || r == '\\' }) {
			if component == ".." {
				result.fail("invalid-target", ".", "Select a local architecture root without traversal")
				return
			}
		}
	}
	options.Include = slices.Clone(options.Include)
	options.Ignore = slices.Clone(options.Ignore)
	for _, patterns := range [][]string{options.Include, options.Ignore} {
		for _, glob := range patterns {
			if !safeName(glob) || !doublestar.ValidatePattern(glob) {
				result.fail("invalid-filter", ".", "Use normalized project-relative glob filters")
				return
			}
		}
		slices.Sort(patterns)
	}
	if result.debug != nil {
		result.debug.Filters.Include = append([]string{}, options.Include...)
		result.debug.Filters.Ignore = append([]string{}, options.Ignore...)
	}
	reader, err := options.Open(ctx, root, options.Limits)
	if err != nil {
		result.fail(reason(err), ".", "Could not safely open the project root")
		return
	}
	defer reader.Close()
	defer func() {
		if result.debug != nil {
			result.debug.Budget.Used = DebugUsage(reader.Usage())
		}
	}()
	target := reader
	if options.Target != "" {
		target, err = options.Open(ctx, options.Target, options.Limits)
		if err != nil {
			result.fail(reason(err), ".", "Could not safely open the target architecture")
			return
		}
		defer target.Close()
	}
	config := result.loadArchitecture(ctx, target, options)
	if result.State == "error" || len(result.Unassessed) > 0 {
		return
	}
	scan := scanner{ctx: ctx, reader: reader, config: config, options: options, result: &result}
	scan.initDebug()
	if patterns := scan.loadIgnore(".archbaseignore", "", "project-ignore"); len(patterns) > 0 {
		scan.projectIgnores = patterns
	}
	if len(files) > 0 {
		for _, name := range files {
			info, e := reader.Lstat(name)
			if e != nil || !info.Mode().IsRegular() {
				if e == nil {
					e = ErrBoundary
				}
				result.fail(reason(e), name, "Select a regular project file")
				return
			}
		}
		scan.loadAncestorIgnores(files)
		for _, name := range files {
			scan.file(name)
		}
	} else {
		scan.walk(".")
	}
	if options.Target != "" {
		if err = target.Verify(); err != nil {
			result.skip(".", "target-snapshot", reason(err))
		}
	}
	if err = reader.Verify(); err != nil {
		result.skip(".", "snapshot", reason(err))
	}
	return
}

type scanner struct {
	ctx            context.Context
	reader         Reader
	config         architecture
	options        VerifyOptions
	result         *Verification
	projectIgnores []ignorePattern
	gitIgnores     []ignorePattern
	checkIndex     map[string]*DebugCheck
	scopeIndex     map[string]int
}

// ProjectPath restricts agent-supplied source paths to the auditor's boundary.
func ProjectPath(name string) bool {
	return safeName(name) && name != "." && !ignoredPath(name)
}

var defaultIgnoredDirectories = map[string]bool{
	".archbase": true, ".archbase.lock": true, ".git": true, ".hg": true, ".svn": true,
	"node_modules": true, "vendor": true, ".venv": true, "venv": true, "__pycache__": true,
	".next": true, ".nuxt": true, ".svelte-kit": true, ".turbo": true, "dist": true, "build": true,
	"coverage": true, "bin": true, "obj": true, "target": true, "playwright-report": true, "test-results": true,
	".serena-local": true, ".pytest_cache": true, ".mypy_cache": true, ".ruff_cache": true,
	".tox": true, ".nox": true, ".eggs": true, ".cache": true, ".parcel-cache": true,
	".dart_tool": true, ".gradle": true, ".terraform": true, ".yarn": true, ".pnpm-store": true,
}

func hardIgnoredPath(name string) bool {
	for _, part := range strings.Split(strings.ToLower(name), "/") {
		if part == ".archbase" || part == ".archbase.lock" || part == ".git" || part == ".hg" || part == ".svn" {
			return true
		}
	}
	return false
}

func defaultIgnoredInfo(name string) (string, string) {
	parts := strings.Split(name, "/")
	for i, part := range parts {
		if defaultIgnoredDirectories[strings.ToLower(part)] {
			return strings.Join(parts[:i+1], "/"), "default-ignored"
		}
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".exe", ".dll", ".so", ".dylib", ".a", ".o", ".class", ".jar", ".zip", ".gz", ".tar", ".7z", ".png", ".jpg", ".jpeg", ".gif", ".webp", ".ico", ".pdf", ".woff", ".woff2", ".wasm", ".pyc", ".db", ".sqlite", ".mp3", ".mp4":
		return name, "binary-file"
	}
	return "", ""
}

func defaultIgnoredReason(name string) string {
	_, reason := defaultIgnoredInfo(name)
	return reason
}

func ignoredPath(name string) bool {
	return excluded(name) || hardIgnoredPath(name) || defaultIgnoredReason(name) != ""
}

func matches(patterns []string, name string) bool {
	for _, glob := range patterns {
		if doublestar.MatchUnvalidated(glob, name) {
			return true
		}
	}
	return false
}

func (s *scanner) initDebug() {
	if s.result.debug == nil {
		return
	}
	s.checkIndex = map[string]*DebugCheck{}
	for ri := range s.result.debug.Rules {
		rule := &s.result.debug.Rules[ri]
		for ci := range rule.Checks {
			check := &rule.Checks[ci]
			s.checkIndex[rule.ID+"/"+check.ID] = check
		}
	}
	s.scopeIndex = map[string]int{}
	for i := range s.result.debug.Scopes {
		s.scopeIndex[s.result.debug.Scopes[i].Path] = i
	}
}

func (s *scanner) loadIgnore(name, base, source string) []ignorePattern {
	data, err := s.reader.ReadFile(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		s.result.skip(name, source, reason(err))
		return nil
	}
	patterns := parseIgnoreFile(data, base, source)
	s.result.addIgnorePatterns(patterns)
	return patterns
}

func (s *scanner) loadAncestorIgnores(files []string) {
	loaded := map[string]bool{}
	load := func(dir string) {
		if loaded[dir] {
			return
		}
		loaded[dir] = true
		if patterns := s.loadIgnore(path.Join(dir, ".gitignore"), ignoreFileBase(dir), "gitignore"); len(patterns) > 0 {
			s.gitIgnores = append(s.gitIgnores, patterns...)
		}
	}
	load(".")
	for _, name := range files {
		dir := path.Dir(name)
		if dir == "." {
			continue
		}
		parts := strings.Split(dir, "/")
		for i := 1; i <= len(parts); i++ {
			load(path.Join(parts[:i]...))
		}
	}
}

func (s *scanner) matchIgnores(name string, isDir bool) (ignoreDecision, string) {
	if decision := matchIgnorePatterns(s.projectIgnores, name, isDir); decision != ignoreNoMatch {
		return decision, "project-ignore"
	}
	if decision := matchIgnorePatterns(s.gitIgnores, name, isDir); decision != ignoreNoMatch {
		return decision, "gitignore"
	}
	return ignoreNoMatch, ""
}

func (s *scanner) exclusionReason(name string, isDir bool) string {
	if excluded(name) {
		return "sensitive-path"
	}
	if hardIgnoredPath(name) {
		return "metadata-path"
	}
	if matches(s.options.Ignore, name) {
		return "cli-ignore"
	}
	decision, source := s.matchIgnores(name, isDir)
	if decision == ignoreExclude {
		allowed := false
		if len(s.options.Include) > 0 {
			if isDir {
				allowed = explicitIncludeDir(s.options.Include, name)
			} else {
				allowed = explicitIncludeFile(s.options.Include, name, "")
			}
		}
		if !allowed {
			return source
		}
	}
	if decision != ignoreInclude {
		if ignoredRoot, reason := defaultIgnoredInfo(name); reason != "" {
			allowed := false
			if len(s.options.Include) > 0 {
				if isDir {
					allowed = explicitIncludeDir(s.options.Include, name)
				} else {
					allowed = explicitIncludeFile(s.options.Include, name, ignoredRoot)
				}
			}
			if !allowed {
				return reason
			}
		}
	}
	if !isDir && len(s.options.Include) > 0 && !matches(s.options.Include, name) {
		return "include-filter"
	}
	return ""
}

func (s *scanner) skipFile(name, state, why string) {
	s.result.Files = append(s.result.Files, FileResult{name, state})
	if why == "sensitive-path" {
		return
	}
	s.result.addDebugFile(name, state, why)
}

func (s *scanner) walk(dir string) {
	mark := len(s.gitIgnores)
	if patterns := s.loadIgnore(path.Join(dir, ".gitignore"), ignoreFileBase(dir), "gitignore"); len(patterns) > 0 {
		s.gitIgnores = append(s.gitIgnores, patterns...)
	}
	defer func() { s.gitIgnores = s.gitIgnores[:mark] }()
	entries, err := s.reader.ReadDir(dir)
	if err != nil {
		s.result.skip(dir, "enumeration", reason(err))
		return
	}
	for _, entry := range entries {
		if err := s.ctx.Err(); err != nil {
			s.result.skip(dir, "enumeration", reason(err))
			return
		}
		name := path.Join(dir, entry.Name())
		if !safeName(entry.Name()) || !safeName(name) {
			s.result.skip(dir, "enumeration", "invalid-name")
			continue
		}
		isDir := entry.IsDir()
		if reason := s.exclusionReason(name, isDir); reason != "" {
			s.result.addExclusion(reason, name)
			if !isDir {
				s.skipFile(name, "ignored", reason)
			}
			continue
		}
		if entry.Type()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
			s.result.skip(name, "enumeration", "unsafe-path-or-link")
			s.skipFile(name, "unevaluated", "unsafe-path-or-link")
			continue
		}
		if isDir {
			s.walk(name)
			continue
		}
		if !entry.Type().IsRegular() {
			s.result.skip(name, "enumeration", "non-regular-file")
			s.skipFile(name, "unevaluated", "non-regular-file")
			continue
		}
		state, why := s.evaluate(name)
		s.skipFile(name, state, why)
	}
}

func (s *scanner) file(name string) {
	if reason := s.exclusionReason(name, false); reason != "" {
		s.result.addExclusion(reason, name)
		s.skipFile(name, "ignored", reason)
		return
	}
	state, why := s.evaluate(name)
	s.skipFile(name, state, why)
}

func (s *scanner) evaluate(name string) (string, string) {
	scope := workspace.NearestScope(s.config.index, name)
	if scope == nil {
		return "no-checks", "no-scope"
	}
	if idx, ok := s.scopeIndex[scope.Scope.Path]; ok {
		s.result.debug.Scopes[idx].Files++
	}
	s.result.debug.Summary.ScopedFiles++
	before, skipped := len(s.result.Findings), len(s.result.Unassessed)
	var data []byte
	var hash string
	var imports []goImport
	var importErr error
	parsed := false
	ruleMatched := false
	checkMatched := false
	for _, rule := range s.config.rules {
		applicable := false
		for _, binding := range rule.Scopes {
			if s.config.applies(scope, binding, name) {
				applicable = true
				break
			}
		}
		if !applicable {
			continue
		}
		if !ruleMatched {
			ruleMatched = true
			s.result.debug.Summary.RuleMatchedFiles++
		}
		for _, check := range rule.Checks {
			if err := s.ctx.Err(); err != nil {
				s.result.skip(name, "evaluation", reason(err))
				return "unevaluated", reason(err)
			}
			if !doublestar.MatchUnvalidated(check.Files, name) {
				continue
			}
			if !checkMatched {
				checkMatched = true
				s.result.debug.Summary.CheckMatchedFiles++
			}
			if stat := s.checkIndex[rule.ID+"/"+check.ID]; stat != nil {
				stat.Matched++
			}
			if hash == "" {
				var err error
				data, err = s.reader.ReadFile(name)
				if err != nil {
					s.result.skip(name, "read", reason(err))
					return "unevaluated", reason(err)
				}
				if bytes.IndexByte(data, 0) >= 0 {
					return "ignored", "binary-content"
				}
				if !utf8.Valid(data) {
					s.result.skip(name, "read", "unsupported-encoding")
					return "unevaluated", "unsupported-encoding"
				}
				hash = digest(data)
			}
			if check.Kind == "go-import" && !parsed {
				imports, importErr = readImports(name, data)
				parsed = true
			}
			evidence := Evidence{Path: name, SHA256: hash, Expected: check.Value}
			switch check.Kind {
			case "name", "path":
				actual := name
				if check.Kind == "name" {
					actual = path.Base(name)
				}
				if !doublestar.MatchUnvalidated(check.Value, actual) {
					evidence.Actual = actual
					s.result.violation(rule.ID, check, evidence)
				}
			case "required-file":
				if ignoredPath(check.Value) || matches(s.options.Ignore, check.Value) {
					s.unassessed(rule.ID, check.ID, name, "required-path-excluded")
					continue
				}
				info, e := s.reader.Lstat(check.Value)
				if errors.Is(e, fs.ErrNotExist) || (e == nil && !info.Mode().IsRegular()) {
					evidence.Actual = "missing-regular-file"
					s.result.violation(rule.ID, check, evidence)
				} else if e != nil {
					s.unassessed(rule.ID, check.ID, name, reason(e))
				}
			case "go-import":
				if importErr != nil {
					s.unassessed(rule.ID, check.ID, name, importErr.Error())
					continue
				}
				for _, imp := range imports {
					if imp.path == check.Value || strings.HasPrefix(imp.path, check.Value+"/") {
						evidence.Line = imp.line
						evidence.Actual = imp.path
						s.result.violation(rule.ID, check, evidence)
					}
				}
			}
		}
	}
	if len(s.result.Unassessed) > skipped {
		return "unevaluated", "unassessed-check"
	}
	if len(s.result.Findings) > before {
		return "nonconforming", "matched-check"
	}
	if hash != "" {
		return "conforming", "matched-check"
	}
	if !ruleMatched {
		return "no-checks", "no-applicable-rule"
	}
	if !checkMatched {
		return "no-checks", "no-matching-check"
	}
	return "no-checks", "no-matching-check"
}

func (s *scanner) unassessed(rule, check, name, why string) {
	s.result.Unassessed = append(s.result.Unassessed, Unassessed{rule, check, name, why})
}

type goImport struct {
	path string
	line int
}

func readImports(name string, data []byte) ([]goImport, error) {
	if path.Ext(name) != ".go" {
		return nil, errors.New("unsupported-language")
	}
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, name, data, parser.SkipObjectResolution)
	if err != nil {
		return nil, errors.New("invalid-go-syntax")
	}
	imports := make([]goImport, 0, len(file.Imports))
	for _, spec := range file.Imports {
		value, err := strconv.Unquote(spec.Path.Value)
		if err != nil || !safeName(value) || value == "." || strings.ContainsAny(value, " \t") {
			return nil, errors.New("unresolved-go-import")
		}
		imports = append(imports, goImport{value, set.PositionFor(spec.Path.Pos(), false).Line})
	}
	return imports, nil
}
