package contracts

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/EnzoCaetano015/Archbase/schemas"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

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
