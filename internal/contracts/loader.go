package contracts

import (
	"fmt"
	"io/fs"
	"os"
)

type Kind string

const (
	ManifestKind  Kind = "manifest"
	ScopeKind     Kind = "scope"
	RuleKind      Kind = "rule"
	WorkspaceKind Kind = "workspace"
)

var schemaFiles = map[Kind]string{
	ManifestKind:  "manifest.schema.json",
	ScopeKind:     "scope.schema.json",
	RuleKind:      "rule.schema.json",
	WorkspaceKind: "workspace.schema.json",
}

type ValidationError struct {
	Kind  Kind
	Path  string
	Field string
	Cause error
}

func (e *ValidationError) Error() string {
	field := ""
	if e.Field != "" {
		field = " field " + e.Field
	}
	return fmt.Sprintf("invalid %s %q%s: %v", e.Kind, e.Path, field, e.Cause)
}

func (e *ValidationError) Unwrap() error { return e.Cause }

func LoadManifest(path string) (Manifest, error) {
	var result Manifest
	err := loadFile(ManifestKind, path, &result)
	if err == nil {
		err = validateManifestPaths(path, result)
	}
	return result, err
}

func LoadManifestFS(fsys fs.FS, path string) (Manifest, error) {
	var result Manifest
	data, err := fs.ReadFile(fsys, path)
	if err != nil {
		return result, &ValidationError{Kind: ManifestKind, Path: path, Cause: err}
	}
	err = decodeAndValidate(ManifestKind, path, data, &result)
	if err == nil {
		err = validateManifestPaths(path, result)
	}
	return result, err
}

func LoadScope(path string) (Scope, error) {
	var result Scope
	err := loadFile(ScopeKind, path, &result)
	return result, err
}

func LoadRule(path string) (Rule, error) {
	var result Rule
	err := loadFile(RuleKind, path, &result)
	if err == nil {
		err = validateRuleSemantics(path, result)
	}
	return result, err
}

func LoadRuleFS(fsys fs.FS, filePath string) (Rule, error) {
	var result Rule
	data, err := fs.ReadFile(fsys, filePath)
	if err != nil {
		return result, &ValidationError{Kind: RuleKind, Path: filePath, Cause: err}
	}
	err = decodeAndValidate(RuleKind, filePath, data, &result)
	if err == nil {
		err = validateRuleSemantics(filePath, result)
	}
	return result, err
}

// EncodeManifest serializes a manifest and validates the resulting public contract.
func EncodeManifest(manifest Manifest) ([]byte, error) {
	if err := validateManifestPaths("manifest.yaml", manifest); err != nil {
		return nil, err
	}
	return encodeAndValidate(ManifestKind, "manifest.yaml", manifest)
}

// EncodeRule serializes a rule and validates the resulting public contract.
func EncodeRule(rule Rule) ([]byte, error) {
	if err := validateRuleSemantics("rule.yaml", rule); err != nil {
		return nil, err
	}
	return encodeAndValidate(RuleKind, "rule.yaml", rule)
}

func loadFile(kind Kind, path string, destination any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return &ValidationError{Kind: kind, Path: path, Cause: err}
	}
	return decodeAndValidate(kind, path, data, destination)
}
