package websrv

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// JSONSyntaxError reports malformed JSON in the request body.
type JSONSyntaxError struct {
	// Offset is the 1-based byte offset of the error.
	Offset int64
	Err    error
}

func (e JSONSyntaxError) Error() string {
	return fmt.Sprintf("body contains badly-formed JSON (at character %d)", e.Offset)
}

func (e JSONSyntaxError) Unwrap() error {
	return e.Err
}

// JSONTypeError reports a JSON value that cannot be decoded into the target Go type.
type JSONTypeError struct {
	// Field is the JSON pointer to the value with the incorrect type.
	Field string
	// Offset is the 1-based byte offset of the value.
	Offset int64
	Err    error
}

func (e JSONTypeError) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("body contains incorrect JSON type for field %q", e.Field)
	}

	return fmt.Sprintf("body contains incorrect JSON type (at character %d)", e.Offset)
}

func (e JSONTypeError) Unwrap() error {
	return e.Err
}

// JSONTargetError reports that the decode target is not a non-nil pointer.
type JSONTargetError struct {
	Err error
}

func (e JSONTargetError) Error() string {
	return fmt.Sprintf("invalid unmarshal error: %v", e.Err)
}

func (e JSONTargetError) Unwrap() error {
	return e.Err
}

// JSONMultipleValuesError reports more than one JSON value in the request body.
type JSONMultipleValuesError struct {
	Err error
}

func (e JSONMultipleValuesError) Error() string {
	return "body must only contain a single JSON value"
}

func (e JSONMultipleValuesError) Unwrap() error {
	return e.Err
}

func IsDecodeJSONError(err error) bool {
	if err == nil {
		return false
	}

	if _, ok := errors.AsType[JSONSyntaxError](err); ok {
		return true
	}

	if _, ok := errors.AsType[JSONTypeError](err); ok {
		return true
	}

	if _, ok := errors.AsType[JSONTargetError](err); ok {
		return true
	}

	if _, ok := errors.AsType[JSONMultipleValuesError](err); ok {
		return true
	}

	return false
}

func DecodeJSON[T any](r *http.Request, dst T) error {
	dec := jsontext.NewDecoder(r.Body)
	defer r.Body.Close()

	err := json.UnmarshalDecode(dec, dst)
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}

		if syntacticError, ok := errors.AsType[*jsontext.SyntacticError](err); ok {
			return JSONSyntaxError{
				Offset: syntacticError.ByteOffset + 1,
				Err:    err,
			}
		}

		if semanticError, ok := errors.AsType[*json.SemanticError](err); ok {
			if semanticError.JSONKind == jsontext.KindInvalid {
				return JSONTargetError{Err: err}
			}

			return JSONTypeError{
				Field:  string(semanticError.JSONPointer),
				Offset: semanticError.ByteOffset + 1,
				Err:    err,
			}
		}

		return err
	}

	if err := json.UnmarshalDecode(dec, &struct{}{}); !errors.Is(err, io.EOF) {
		return JSONMultipleValuesError{Err: err}
	}

	return nil
}
