package oaspec

import (
	"github.com/guregu/null/v6"
)

type WithContentOrSchema struct {
	Schema null.Value[Schema] `json:"schema,omitzero"`
	WithContent
}

func (o *WithContentOrSchema) SetSchema(s *Schema) {
	o.Content = nil
	o.Schema = null.ValueFromPtr(s)
}

func (o *WithContentOrSchema) AddContent(contentType string, mt *MediaType) {
	o.Schema = null.Value[Schema]{}
	o.WithContent.AddContent(contentType, mt)
}

type WithContent struct {
	Content map[string]*MediaType `json:"content,omitzero"`
}

func (o *WithContent) AddContent(contentType string, mt *MediaType) {
	if mt == nil {
		return
	}
	if o.Content == nil {
		o.Content = make(map[string]*MediaType)
	}
	o.Content[contentType] = mt
}

func NewMediaTypeWithSchema(s *Schema) *MediaType {
	mt := &MediaType{}
	mt.Schema = null.ValueFromPtr(s)
	return mt
}

func (m *MediaType) WithSchema(schema *Schema) *MediaType {
	m.Schema = null.ValueFromPtr(schema)
	return m
}

func (m *MediaType) WithExample(value any) *MediaType {
	m.Example = value
	return m
}

type MediaType struct {
	MediaTypeObject
	SpecExtensions
}

type MediaTypeObject struct {
	Schema  null.Value[Schema] `json:"schema,omitzero"`
	Example any                `json:"example,omitzero"`
	WithExamples
	WithEncoding
}

type WithEncoding struct {
	Encoding map[string]*Encoding `json:"encoding,omitzero"`
}

func (o *WithEncoding) AddEncoding(name string, e *Encoding) {
	if e == nil {
		return
	}
	if o.Encoding == nil {
		o.Encoding = make(map[string]*Encoding)
	}
	o.Encoding[name] = e
}

type Encoding struct {
	EncodingObject
	SpecExtensions
}

type EncodingObject struct {
	ContentType string `json:"contentType,omitzero"`
	WithHeaders
	Style         ParameterStyle `json:"style,omitzero"`
	Explode       bool           `json:"explode,omitzero"`
	AllowReserved bool           `json:"allowReserved,omitzero"`
}
