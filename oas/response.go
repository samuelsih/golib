package oas

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
)

// Responder is the constraint for handler response types. Headers and status
// codes can be set through Ctx.W().
type Responder interface {
	WriteResponse(w http.ResponseWriter) error
}

// EmptyResp writes no body.
type EmptyResp struct{}

func (EmptyResp) WriteResponse(http.ResponseWriter) error {
	return nil
}

// JSONResp writes Body encoded as JSON.
type JSONResp[T any] struct {
	Body T
}

func (r JSONResp[T]) WriteResponse(w http.ResponseWriter) error {
	if w.Header().Get("Content-Type") == "" {
		w.Header().Set("Content-Type", "application/json")
	}

	if err := json.MarshalWrite(w, r.Body); err != nil {
		return fmt.Errorf("oas: encode json body: %w", err)
	}

	return nil
}

// ByteResp writes raw bytes.
type ByteResp []byte

func (r ByteResp) WriteResponse(w http.ResponseWriter) error {
	if _, err := w.Write(r); err != nil {
		return fmt.Errorf("oas: write response body: %w", err)
	}

	return nil
}

// StringResp writes a raw string.
type StringResp string

func (r StringResp) WriteResponse(w http.ResponseWriter) error {
	if _, err := io.WriteString(w, string(r)); err != nil {
		return fmt.Errorf("oas: write response body: %w", err)
	}

	return nil
}
