package oas

import (
	"reflect"
	"strings"

	"github.com/samuelsih/golib/oaspec"
)

// HeaderSchema is a fluent response header definition.
type HeaderSchema[T any] struct {
	*schemaBase[T, *HeaderSchema[T]]
	header *oaspec.Header
}

func (h *HeaderSchema[T]) Schema(value *oaspec.Schema) *HeaderSchema[T] {
	if value != nil {
		*h.schema = *value
	}
	h.header.SetSchema(h.schema)
	return h
}

func (h *HeaderSchema[T]) Description(value string) *HeaderSchema[T] {
	h.header.Description = value
	return h
}

func (h *HeaderSchema[T]) Required() *HeaderSchema[T] {
	h.header.Required = true
	return h
}

func (h *HeaderSchema[T]) Deprecated() *HeaderSchema[T] {
	h.header.Deprecated = true
	h.schema.Deprecated = true
	return h
}

func (h *HeaderSchema[T]) Example(value T) *HeaderSchema[T] {
	h.header.Example = value
	return h
}

func (h *HeaderSchema[T]) NamedExample(name string, value T) *HeaderSchema[T] {
	if name == "" {
		name = nextExampleName(h.header.Examples)
	}
	h.header.AddExample(name, &oaspec.Example{Value: value})
	return h
}

func (h *HeaderSchema[T]) Examples(values ...T) *HeaderSchema[T] {
	for _, value := range values {
		h.header.AddExample(nextExampleName(h.header.Examples), &oaspec.Example{Value: value})
	}
	return h
}

func (h *HeaderSchema[T]) Extensions(value map[string]any) *HeaderSchema[T] {
	for key, item := range value {
		h.header.AddExtension(key, item)
	}
	return h
}

type responseHeader struct {
	name   string
	header *oaspec.Header
	schema *oaspec.Schema
}

func (h *responseHeader) toHeader() *oaspec.Header {
	if !isZeroSchema(h.schema) {
		h.header.SetSchema(h.schema)
	}
	return h.header
}

type responseHeaderSet struct {
	byKey map[string]*responseHeader
}

func newResponseHeaderSet() responseHeaderSet {
	return responseHeaderSet{byKey: make(map[string]*responseHeader)}
}

func (s *responseHeaderSet) ensure(name string, typ reflect.Type, required bool) *responseHeader {
	if s.byKey == nil {
		s.byKey = make(map[string]*responseHeader)
	}
	key := strings.ToLower(name)
	if entry := s.byKey[key]; entry != nil {
		return entry
	}

	schema := &oaspec.Schema{}
	if typ != nil {
		schema = schemaForType(typ)
	}
	entry := &responseHeader{
		name:   name,
		header: &oaspec.Header{Required: required},
		schema: schema,
	}
	s.byKey[key] = entry
	return entry
}

func (s *responseHeaderSet) ensureSetCookie() *responseHeader {
	entry := s.ensure("Set-Cookie", nil, false)
	if isZeroSchema(entry.schema) {
		*entry.schema = *schemaForType(reflect.TypeFor[string]())
	}
	return entry
}

func (s responseHeaderSet) toMap() map[string]*oaspec.Header {
	if len(s.byKey) == 0 {
		return nil
	}

	headers := make(map[string]*oaspec.Header, len(s.byKey))
	for _, entry := range s.byKey {
		headers[entry.name] = entry.toHeader()
	}
	return headers
}

func inertHeader[T any]() *HeaderSchema[T] {
	header := &HeaderSchema[T]{header: &oaspec.Header{}}
	header.schemaBase = newSchemaBase[T, *HeaderSchema[T]](&oaspec.Schema{}, header)
	return header
}

func newHeaderSchema[T any](entry *responseHeader) *HeaderSchema[T] {
	header := &HeaderSchema[T]{header: entry.header}
	header.schemaBase = newSchemaBase[T, *HeaderSchema[T]](entry.schema, header)
	return header
}

func headerFieldRequired(t reflect.Type) bool {
	return t.Kind() != reflect.Pointer
}
