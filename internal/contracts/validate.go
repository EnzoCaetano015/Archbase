package contracts

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/bmatcuk/doublestar/v4"
)

func validateManifestPaths(sourcePath string, manifest Manifest) error {
	for index, file := range manifest.Structure.Files {
		if file.Format == "markdown-code" && !strings.HasSuffix(file.Source, ".md") {
			return &ValidationError{Kind: ManifestKind, Path: sourcePath, Field: fmt.Sprintf("/structure/files/%d/source", index), Cause: errors.New("markdown-code source must end in .md")}
		}
		for field, value := range map[string]string{"source": file.Source, "destination": file.Destination} {
			if !safeRelativePath(value) {
				return &ValidationError{
					Kind:  ManifestKind,
					Path:  sourcePath,
					Field: fmt.Sprintf("/structure/files/%d/%s", index, field),
					Cause: fmt.Errorf("path must be relative and remain inside the pattern root: %q", value),
				}
			}
		}
	}
	return nil
}

func validateRuleSemantics(sourcePath string, rule Rule) error {
	ids := make(map[string]bool, len(rule.Checks))
	for i, check := range rule.Checks {
		valid := !ids[check.ID] && safeCheckPath(check.Files) && safeCheckPath(check.Value)
		switch check.Kind {
		case "name":
			valid = valid && !strings.Contains(check.Value, "/")
		case "required-file", "go-import":
			valid = valid && !strings.ContainsAny(check.Value, "*?[]{}")
		}
		if !valid {
			return &ValidationError{Kind: RuleKind, Path: sourcePath, Field: fmt.Sprintf("/checks/%d", i), Cause: errors.New("duplicate check ID or invalid check path, glob or value")}
		}
		ids[check.ID] = true
	}
	associations := make(map[string]int, len(rule.Scopes))
	for index, scope := range rule.Scopes {
		if !safeRulePath(scope.Path) {
			return &ValidationError{
				Kind:  RuleKind,
				Path:  sourcePath,
				Field: fmt.Sprintf("/scopes/%d/path", index),
				Cause: fmt.Errorf("path must be a normalized slash-separated relative glob: %q", scope.Path),
			}
		}
		key := scope.Path + "\x00" + scope.Pattern
		if previous, exists := associations[key]; exists {
			return &ValidationError{
				Kind:  RuleKind,
				Path:  sourcePath,
				Field: fmt.Sprintf("/scopes/%d", index),
				Cause: fmt.Errorf("duplicate path and pattern association; first declared at index %d", previous),
			}
		}
		associations[key] = index
	}
	for index, ruleText := range rule.Rules {
		if strings.TrimSpace(ruleText) == "" {
			return &ValidationError{
				Kind:  RuleKind,
				Path:  sourcePath,
				Field: fmt.Sprintf("/rules/%d", index),
				Cause: errors.New("architectural restriction must contain non-whitespace text"),
			}
		}
	}
	return nil
}

func safeCheckPath(value string) bool {
	return fs.ValidPath(value) && value != "." && !strings.ContainsAny(value, "\\:") && strings.IndexFunc(value, unicode.IsControl) < 0 && doublestar.ValidatePattern(value)
}

func safeRulePath(value string) bool {
	if value == "" || strings.Contains(value, "\\") || strings.HasPrefix(value, "/") || filepath.IsAbs(value) || filepath.VolumeName(value) != "" {
		return false
	}
	cleaned := path.Clean(value)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || cleaned != value {
		return false
	}
	_, err := path.Match(value, "")
	return err == nil
}

func safeRelativePath(value string) bool {
	if value == "" || filepath.IsAbs(value) || filepath.VolumeName(value) != "" {
		return false
	}
	normalized := strings.ReplaceAll(value, "\\", "/")
	cleaned := filepath.ToSlash(filepath.Clean(filepath.FromSlash(normalized)))
	return cleaned != ".." && !strings.HasPrefix(cleaned, "../") && cleaned != "."
}
