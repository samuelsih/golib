package parser

import "fmt"

// ForAnnotatedStruct loads the first struct declared after line in path.
//
// It is used by the go:generate directive that is attached to a struct:
//
//	//go:generate oasparser
//	type BindRequest struct { ... }
func ForAnnotatedStruct(path string, line int) (RequestStruct, error) {
	if path == "" {
		path = "."
	}

	if line <= 0 {
		return RequestStruct{}, fmt.Errorf("oas/parser: directive line must be positive")
	}

	src, err := LoadSource(path)
	if err != nil {
		return RequestStruct{}, err
	}

	file, spec, err := src.FindStructAtLine(line)
	if err != nil {
		return RequestStruct{}, err
	}

	return NewRequestStruct(src, file, spec), nil
}
