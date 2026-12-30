package diagnostics

import (
	"path"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

type ignoreDecision int

const (
	ignoreNoMatch ignoreDecision = iota
	ignoreExclude
	ignoreInclude
)

type ignorePattern struct {
	base     string
	pattern  string
	raw      string
	source   string
	negate   bool
	dirOnly  bool
	anchored bool
}

func parseIgnoreFile(data []byte, base, source string) []ignorePattern {
	base = strings.Trim(base, "/")
	patterns := make([]ignorePattern, 0)
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSuffix(raw, "\r")
		if line == "" {
			continue
		}
		original := strings.TrimRight(line, " \t")
		if original == "" {
			continue
		}
		negate := false
		if strings.HasPrefix(original, `\#`) || strings.HasPrefix(original, `\!`) {
			original = original[1:]
		} else {
			if strings.HasPrefix(original, "#") {
				continue
			}
			if strings.HasPrefix(original, "!") {
				negate = true
				original = strings.TrimSpace(original[1:])
			}
		}
		original = strings.TrimRight(original, " \t")
		if original == "" {
			continue
		}
		pattern := original
		dirOnly := strings.HasSuffix(pattern, "/")
		if dirOnly {
			pattern = strings.TrimSuffix(pattern, "/")
		}
		anchored := false
		if strings.HasPrefix(pattern, "/") {
			anchored = true
			pattern = strings.TrimPrefix(pattern, "/")
		}
		if strings.Contains(pattern, "/") {
			anchored = true
		}
		if pattern == "" || !doublestar.ValidatePattern(pattern) {
			continue
		}
		patterns = append(patterns, ignorePattern{
			base: base, pattern: pattern, raw: strings.TrimSpace(line), source: source,
			negate: negate, dirOnly: dirOnly, anchored: anchored,
		})
	}
	return patterns
}

func (p ignorePattern) match(name string, isDir bool) ignoreDecision {
	rel := name
	if p.base != "" {
		if name == p.base || !strings.HasPrefix(name, p.base+"/") {
			return ignoreNoMatch
		}
		rel = strings.TrimPrefix(name, p.base+"/")
	}
	if p.negate {
		if p.dirOnly && !isDir {
			return ignoreNoMatch
		}
		subject := path.Base(rel)
		if p.anchored {
			subject = rel
		}
		if ok, err := doublestar.Match(p.pattern, subject); err == nil && ok {
			return ignoreInclude
		}
		return ignoreNoMatch
	}
	parts := strings.Split(rel, "/")
	matched := false
	if !p.anchored {
		for i, part := range parts {
			partIsDir := i < len(parts)-1 || isDir
			if p.dirOnly && !partIsDir {
				continue
			}
			if ok, err := doublestar.Match(p.pattern, part); err == nil && ok {
				matched = true
				break
			}
		}
	} else {
		for i := 1; i <= len(parts); i++ {
			prefixIsDir := i < len(parts) || isDir
			if p.dirOnly && !prefixIsDir {
				continue
			}
			if ok, err := doublestar.Match(p.pattern, strings.Join(parts[:i], "/")); err == nil && ok {
				matched = true
				break
			}
		}
	}
	if !matched {
		return ignoreNoMatch
	}
	return ignoreExclude
}

func matchIgnorePatterns(patterns []ignorePattern, name string, isDir bool) ignoreDecision {
	for i := len(patterns) - 1; i >= 0; i-- {
		if decision := patterns[i].match(name, isDir); decision != ignoreNoMatch {
			return decision
		}
	}
	return ignoreNoMatch
}

func literalPrefix(pattern string) string {
	literal := pattern
	if i := strings.IndexAny(literal, "*?[{\\"); i >= 0 {
		literal = literal[:i]
	}
	return strings.TrimRight(literal, "/")
}

func explicitIncludeDir(patterns []string, name string) bool {
	for _, pattern := range patterns {
		literal := literalPrefix(pattern)
		if literal == "" {
			continue
		}
		if literal == name || strings.HasPrefix(literal, name+"/") {
			return true
		}
	}
	return false
}

func explicitIncludeFile(patterns []string, name, ignoredRoot string) bool {
	parent := path.Dir(name)
	for _, pattern := range patterns {
		literal := literalPrefix(pattern)
		if literal == "" || !matches([]string{pattern}, name) {
			continue
		}
		if literal == name || literal == parent || strings.HasPrefix(literal, parent+"/") {
			return true
		}
		if ignoredRoot != "" && (literal == ignoredRoot || strings.HasPrefix(literal, ignoredRoot+"/")) {
			return true
		}
	}
	return false
}

func ignoreFileBase(dir string) string {
	if dir == "." {
		return ""
	}
	return path.Clean(dir)
}
