package contracts

import (
	"encoding/json"
	"fmt"

	"github.com/goccy/go-yaml"
)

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
