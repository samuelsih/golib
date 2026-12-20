package websrv

import (
	"bytes"
	"encoding/json/v2"
	"fmt"
	"io"
	"maps"
	"mime"
	"net/http"
	"reflect"
	"strings"
	"time"

	"github.com/samuelsih/golib/oaspec"
	"github.com/samuelsih/golib/stringx"
)

// Responder is the constraint for handler response types.
type Responder interface {
	WriteResponse(w http.ResponseWriter, r *http.Request) error
}

// ResponseTransformer writes response fields, such as headers and cookies,
// before the response body is written.
type ResponseTransformer interface {
	Transform(w http.ResponseWriter) error
}

// NoopResp writes no body.
type NoopResp struct{}

func (NoopResp) WriteResponse(http.ResponseWriter, *http.Request) error {
	return nil
}

// JSONResp writes Body encoded as JSON.
type JSONResp[T any] struct {
	Body T
}

func (r JSONResp[T]) WriteResponse(w http.ResponseWriter, _ *http.Request) error {
	if w.Header().Get("Content-Type") == "" {
		w.Header().Set("Content-Type", "application/json")
	}

	if err := json.MarshalWrite(w, r.Body); err != nil {
		return fmt.Errorf("websrv: encode json body: %w", err)
	}

	return nil
}

// ByteResp writes raw bytes.
type ByteResp []byte

func (r ByteResp) WriteResponse(w http.ResponseWriter, _ *http.Request) error {
	if w.Header().Get("Content-Type") == "" {
		w.Header().Set("Content-Type", "application/octet-stream")
	}

	if _, err := w.Write(r); err != nil {
		return fmt.Errorf("websrv: write response body: %w", err)
	}

	return nil
}

// StringResp writes a raw string.
type StringResp string

func (r StringResp) WriteResponse(w http.ResponseWriter, _ *http.Request) error {
	if w.Header().Get("Content-Type") == "" {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	}

	if _, err := w.Write(stringx.UnsafeToBytes(string(r))); err != nil {
		return fmt.Errorf("websrv: write response body: %w", err)
	}

	return nil
}

// HTMLResp writes a raw HTML string.
type HTMLResp string

func (r HTMLResp) WriteResponse(w http.ResponseWriter, _ *http.Request) error {
	if w.Header().Get("Content-Type") == "" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	}

	if _, err := w.Write(stringx.UnsafeToBytes(string(r))); err != nil {
		return fmt.Errorf("websrv: write response body: %w", err)
	}

	return nil
}

type SSECtx struct {
	*http.ResponseController
	w http.ResponseWriter
}

func (c SSECtx) WriteBytes(p []byte) error {
	_, err := c.w.Write(p)
	return err
}

func (c SSECtx) WriteString(s string) error {
	_, err := c.w.Write(stringx.UnsafeToBytes(s))
	return err
}

// SSEResp streams a response body.
type SSEResp func(c SSECtx) error

func (r SSEResp) WriteResponse(w http.ResponseWriter, _ *http.Request) error {
	if r == nil {
		return nil
	}

	rc := http.NewResponseController(w)

	if w.Header().Get("Content-Type") == "" {
		w.Header().Set("Content-Type", "text/event-stream")
	}

	if w.Header().Get("Cache-Control") == "" {
		w.Header().Set("Cache-Control", "no-cache")
	}

	if err := r(SSECtx{w: w, ResponseController: rc}); err != nil {
		return fmt.Errorf("websrv: stream response body: %w", err)
	}

	return nil
}

// OctetStreamCtx gives access to the response writer and request while serving
// an octet-stream response.
type OctetStreamCtx struct {
	http.ResponseWriter
	r *http.Request
}

func (c OctetStreamCtx) SetNoCacheControl() {
	c.Header().Set("Cache-Control", "no-store")
}

func (c OctetStreamCtx) SetAttachmentFilename(filename string) {
	c.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": filename}))
}

// ServeContent serves content and restores the response headers if the content
// cannot be served. On failure it returns ServeContentError.
func (c OctetStreamCtx) ServeContent(name string, modtime time.Time, content io.ReadSeeker) error {
	header := c.Header()
	savedHeader := header.Clone()

	w := serveContentWriter{ResponseWriter: c.ResponseWriter}
	http.ServeContent(&w, c.r, name, modtime, content)

	if w.status == 0 {
		return nil
	}

	clear(header)
	maps.Copy(header, savedHeader)

	return ServeContentError{
		Status: w.status,
		Detail: strings.TrimSpace(w.body.String()),
	}
}

// ServeContentError reports an error response produced by http.ServeContent.
type ServeContentError struct {
	Status int
	Detail string
}

func (e ServeContentError) Error() string {
	msg := fmt.Sprintf("%d %s", e.Status, http.StatusText(e.Status))
	if e.Detail == "" {
		return msg
	}

	return msg + ": " + e.Detail
}

// OctetStreamResp writes an application/octet-stream response.
type OctetStreamResp func(r *http.Request, ctx OctetStreamCtx) error

func (r OctetStreamResp) WriteResponse(w http.ResponseWriter, req *http.Request) error {
	if r == nil {
		return nil
	}

	w.Header().Set("Content-Type", "application/octet-stream")

	if err := r(req, OctetStreamCtx{ResponseWriter: w, r: req}); err != nil {
		return fmt.Errorf("websrv: write octet stream response: %w", err)
	}

	return nil
}

// responseSchemaProvider is implemented by built-in responders to supply their
// base content type and schema.
type responseSchemaProvider interface {
	applyResponseSchema(s *RespSchema)
}

func (NoopResp) applyResponseSchema(*RespSchema) {}

func (JSONResp[T]) applyResponseSchema(s *RespSchema) {
	s.setJSONBody(reflect.TypeFor[T]())
}

func (ByteResp) applyResponseSchema(s *RespSchema) {
	s.setContent("application/octet-stream", oaspec.Binary())
}

func (StringResp) applyResponseSchema(s *RespSchema) {
	s.setContent("text/plain", schemaForType(reflect.TypeFor[StringResp]()))
}

func (HTMLResp) applyResponseSchema(s *RespSchema) {
	s.setContent("text/html", schemaForType(reflect.TypeFor[HTMLResp]()))
}

func (SSEResp) applyResponseSchema(s *RespSchema) {
	s.setContent("text/event-stream", oaspec.String())
}

func (OctetStreamResp) applyResponseSchema(s *RespSchema) {
	s.setContent("application/octet-stream", oaspec.Binary())
}

// serveContentWriter captures error responses from http.ServeContent without
// committing them to the underlying writer.
type serveContentWriter struct {
	http.ResponseWriter
	status    int
	body      bytes.Buffer
	committed bool
}

func (w *serveContentWriter) WriteHeader(code int) {
	if w.committed || w.status != 0 {
		return
	}

	if code >= http.StatusBadRequest {
		w.status = code
		return
	}

	w.committed = true
	w.ResponseWriter.WriteHeader(code)
}

func (w *serveContentWriter) Write(p []byte) (int, error) {
	if w.status != 0 {
		return w.body.Write(p)
	}

	w.committed = true
	return w.ResponseWriter.Write(p)
}
