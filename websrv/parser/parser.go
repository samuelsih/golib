package parser

import "fmt"

// ForAnnotatedStruct loads the first struct declared after line in path.
//
// It is used by the go:generate directive that is attached to a struct:
//
//	//go:generate websrvparser
//	type BindRequest struct { ... }
//
// A struct that embeds a response type from response.go is parsed as a response
// and generates a response Transform method.
func ForAnnotatedStruct(path string, line int) (Struct, error) {
	if path == "" {
		path = "."
	}

	if line <= 0 {
		return Struct{}, fmt.Errorf("websrv/parser: directive line must be positive")
	}

	src, err := LoadSource(path)
	if err != nil {
		return Struct{}, err
	}

	file, spec, err := src.FindStructAtLine(line)
	if err != nil {
		return Struct{}, err
	}

	return NewStruct(src, file, spec), nil
}
