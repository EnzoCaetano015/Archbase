package contracts

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"unicode"

	"github.com/EnzoCaetano015/Archbase/schemas"
	"github.com/bmatcuk/doublestar/v4"
	"github.com/goccy/go-yaml"
	"github.com/santhosh-tekuri/jsonschema/v6"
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

// EncodeScope serializes a scope and validates the resulting public contract.
func EncodeScope(scope Scope) ([]byte, error) {
	return encodeAndValidate(ScopeKind, "scope.yaml", scope)
}

// EncodeRule serializes a rule and validates the resulting public contract.
func EncodeRule(rule Rule) ([]byte, error) {
	if err := validateRuleSemantics("rule.yaml", rule); err != nil {
		return nil, err
	}
	return encodeAndValidate(RuleKind, "rule.yaml", rule)
}

func encodeAndValidate(kind Kind, sourcePath string, value any) ([]byte, error) {
	data, err := yaml.Marshal(value)
	if err != nil {
		return nil, &ValidationError{Kind: kind, Path: sourcePath, Cause: fmt.Errorf("encode YAML: %w", err)}
	}
	var decoded any
	if err := decodeAndValidate(kind, sourcePath, data, &decoded); err != nil {
		return nil, err
	}
	return data, nil
}

func loadFile(kind Kind, path string, destination any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return &ValidationError{Kind: kind, Path: path, Cause: err}
	}
	return decodeAndValidate(kind, path, data, destination)
}

func decodeAndValidate(kind Kind, sourcePath string, data []byte, destination any) error {
	var yamlValue any
	if err := yaml.Unmarshal(data, &yamlValue); err != nil {
		return &ValidationError{Kind: kind, Path: sourcePath, Cause: fmt.Errorf("parse YAML: %w", err)}
	}
	jsonData, err := json.Marshal(yamlValue)
	if err != nil {
		return &ValidationError{Kind: kind, Path: sourcePath, Cause: fmt.Errorf("convert YAML to JSON: %w", err)}
	}
	if err := validateJSON(kind, jsonData); err != nil {
		return &ValidationError{Kind: kind, Path: sourcePath, Field: validationField(err), Cause: err}
	}
	if err := yaml.Unmarshal(data, destination); err != nil {
		return &ValidationError{Kind: kind, Path: sourcePath, Cause: fmt.Errorf("decode YAML: %w", err)}
	}
	return nil
}

var schemaMutex sync.Mutex
var compiledSchemas = make(map[Kind]*jsonschema.Schema)

// Embedded schemas are immutable; cache compilation, not validation results.
func compileEmbedded(kind Kind) (*jsonschema.Schema, error) {
	schemaMutex.Lock()
	defer schemaMutex.Unlock()
	if schema, ok := compiledSchemas[kind]; ok {
		return schema, nil
	}
	schemaName, ok := schemaFiles[kind]
	if !ok {
		return nil, fmt.Errorf("unsupported document kind %q", kind)
	}
	schemaData, err := schemas.FS.ReadFile(schemaName)
	if err != nil {
		return nil, fmt.Errorf("read embedded schema: %w", err)
	}
	schemaValue, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaData))
	if err != nil {
		return nil, fmt.Errorf("parse embedded schema: %w", err)
	}
	compiler := jsonschema.NewCompiler()
	if kind == WorkspaceKind {
		data, readErr := schemas.FS.ReadFile("scope.schema.json")
		if readErr != nil {
			return nil, readErr
		}
		value, parseErr := jsonschema.UnmarshalJSON(bytes.NewReader(data))
		if parseErr != nil {
			return nil, parseErr
		}
		if err := compiler.AddResource("https://archbase.dev/schemas/v1/scope.schema.json", value); err != nil {
			return nil, err
		}
	}
	resourceURL := "https://archbase.dev/embedded/" + schemaName
	if err := compiler.AddResource(resourceURL, schemaValue); err != nil {
		return nil, fmt.Errorf("register embedded schema: %w", err)
	}
	compiled, err := compiler.Compile(resourceURL)
	if err != nil {
		return nil, fmt.Errorf("compile embedded schema: %w", err)
	}
	compiledSchemas[kind] = compiled
	return compiled, nil
}

func validateJSON(kind Kind, data []byte) error {
	compiled, err := compileEmbedded(kind)
	if err != nil {
		return err
	}
	instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("parse JSON instance: %w", err)
	}
	return compiled.Validate(instance)
}

func validationField(err error) string {
	var validationErr *jsonschema.ValidationError
	if errors.As(err, &validationErr) {
		if len(validationErr.InstanceLocation) == 0 {
			return "/"
		}
		parts := make([]string, len(validationErr.InstanceLocation))
		for index, part := range validationErr.InstanceLocation {
			part = strings.ReplaceAll(part, "~", "~0")
			parts[index] = strings.ReplaceAll(part, "/", "~1")
		}
		return "/" + strings.Join(parts, "/")
	}
	return ""
}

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
