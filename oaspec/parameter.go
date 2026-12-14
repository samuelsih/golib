package oaspec

import (
	"github.com/guregu/null/v6"
)

func CookieParameter(name string, s *Schema, required bool) *Parameter {
	p := &Parameter{}
	p.Name = name
	p.In = PositionCookie
	p.Required = required
	p.Schema = null.ValueFromPtr(s)
	return p
}

func HeaderParameter(name string, s *Schema, required bool) *Parameter {
	p := &Parameter{}
	p.Name = name
	p.In = PositionHeader
	p.Required = required
	p.Schema = null.ValueFromPtr(s)
	return p
}

func PathParameter(name string, s *Schema) *Parameter {
	p := &Parameter{}
	p.Name = name
	p.In = PositionPath
	p.Required = true
	p.Schema = null.ValueFromPtr(s)
	return p
}

func QueryParameter(name string, s *Schema, required bool) *Parameter {
	p := &Parameter{}
	p.Name = name
	p.In = PositionQuery
	p.Required = required
	p.Schema = null.ValueFromPtr(s)
	return p
}

type WithParameters struct {
	Parameters []*Parameter `json:"parameters,omitzero"`
}

func (object *WithParameters) AddParameter(p *Parameter) {
	if p == nil {
		return
	}
	object.Parameters = append(object.Parameters, p)
}

type Parameter struct {
	Reference
	ParameterObject
	SpecExtensions
}

func (p Parameter) MarshalJSON() ([]byte, error) {
	return marshalReference(p.Reference, struct {
		ParameterObject
		Extensions map[string]any `json:",embed"`
	}{p.ParameterObject, p.SpecExtensions.Extensions})
}

func (p *Parameter) UnmarshalJSON(data []byte) error {
	var value struct {
		ParameterObject
		Extensions map[string]any `json:",embed"`
	}
	found, err := unmarshalReference(data, &p.Reference, &value)
	if err != nil || found {
		return err
	}
	p.ParameterObject = value.ParameterObject
	p.SpecExtensions.Extensions = filterExtensions(value.Extensions)
	return nil
}

func (p *Parameter) WithDesc(desc string) *Parameter {
	p.Description = desc
	return p
}

func (p *Parameter) WithRequired(value bool) *Parameter {
	p.Required = value
	return p
}

func (p *Parameter) WithDeprecated(value bool) *Parameter {
	p.Deprecated = value
	return p
}

func (p *Parameter) WithAllowEmptyValue(value bool) *Parameter {
	p.AllowEmptyValue = value
	return p
}

func (p *Parameter) WithStyle(value ParameterStyle) *Parameter {
	p.Style = value
	return p
}

func (p *Parameter) WithExplode(value bool) *Parameter {
	p.Explode = value
	return p
}

func (p *Parameter) WithAllowReserved(value bool) *Parameter {
	p.AllowReserved = value
	return p
}

func (p *Parameter) WithExample(value any) *Parameter {
	p.Example = value
	return p
}

func (p *Parameter) WithSchema(schema *Schema) *Parameter {
	p.SetSchema(schema)
	return p
}

type WithHeaders struct {
	Headers map[string]*Header `json:"headers,omitzero"`
}

func (object *WithHeaders) AddHeader(name string, h *Header) {
	if h == nil {
		return
	}
	if object.Headers == nil {
		object.Headers = make(map[string]*Header)
	}
	object.Headers[name] = h
}

func NewHeaderWithSchema(s *Schema) *Header {
	h := &Header{}
	h.Schema = null.ValueFromPtr(s)
	return h
}

type Header struct {
	Reference
	ParameterCommonObject
	SpecExtensions
}

func (h *Header) WithDesc(desc string) *Header {
	h.Description = desc
	return h
}

func (h *Header) WithRequired(value bool) *Header {
	h.Required = value
	return h
}

func (h *Header) WithDeprecated(value bool) *Header {
	h.Deprecated = value
	return h
}

func (h *Header) WithAllowEmptyValue(value bool) *Header {
	h.AllowEmptyValue = value
	return h
}

func (h *Header) WithStyle(value ParameterStyle) *Header {
	h.Style = value
	return h
}

func (h *Header) WithExplode(value bool) *Header {
	h.Explode = value
	return h
}

func (h *Header) WithAllowReserved(value bool) *Header {
	h.AllowReserved = value
	return h
}

func (h *Header) WithExample(value any) *Header {
	h.Example = value
	return h
}

func (h *Header) WithSchema(schema *Schema) *Header {
	h.SetSchema(schema)
	return h
}

func (h Header) MarshalJSON() ([]byte, error) {
	return marshalReference(h.Reference, struct {
		ParameterCommonObject
		Extensions map[string]any `json:",embed"`
	}{h.ParameterCommonObject, h.SpecExtensions.Extensions})
}

func (h *Header) UnmarshalJSON(data []byte) error {
	var value struct {
		ParameterCommonObject
		Extensions map[string]any `json:",embed"`
	}
	found, err := unmarshalReference(data, &h.Reference, &value)
	if err != nil || found {
		return err
	}
	h.ParameterCommonObject = value.ParameterCommonObject
	h.SpecExtensions.Extensions = filterExtensions(value.Extensions)
	return nil
}

type ParameterObject struct {
	Name string   `json:"name"`
	In   Position `json:"in"`
	ParameterCommonObject
}

type ParameterCommonObject struct {
	Description     string `json:"description,omitzero"`
	Required        bool   `json:"required,omitzero"`
	Deprecated      bool   `json:"deprecated,omitzero"`
	AllowEmptyValue bool   `json:"allowEmptyValue,omitzero"`

	Style         ParameterStyle `json:"style,omitzero"`
	Explode       bool           `json:"explode,omitzero"`
	AllowReserved bool           `json:"allowReserved,omitzero"`

	WithContentOrSchema
	Example any `json:"example,omitzero"`
	WithExamples
}

type WithExamples struct {
	Examples map[string]*Example `json:"examples,omitzero"`
}

func (o *WithExamples) AddExample(name string, e *Example) {
	if e == nil {
		return
	}
	if o.Examples == nil {
		o.Examples = make(map[string]*Example)
	}
	o.Examples[name] = e
}

type Example struct {
	Reference
	ExampleObject
	SpecExtensions
}

func (e Example) MarshalJSON() ([]byte, error) {
	return marshalReference(e.Reference, struct {
		ExampleObject
		Extensions map[string]any `json:",embed"`
	}{e.ExampleObject, e.SpecExtensions.Extensions})
}

func (e *Example) UnmarshalJSON(data []byte) error {
	var value struct {
		ExampleObject
		Extensions map[string]any `json:",embed"`
	}
	found, err := unmarshalReference(data, &e.Reference, &value)
	if err != nil || found {
		return err
	}
	e.ExampleObject = value.ExampleObject
	e.SpecExtensions.Extensions = filterExtensions(value.Extensions)
	return nil
}

type ExampleObject struct {
	Summary       string `json:"summary,omitzero"`
	Description   string `json:"description,omitzero"`
	Value         any    `json:"value,omitzero"`
	ExternalValue string `json:"externalValue,omitzero"`
}

func NewRequestBody(desc string, required bool) *RequestBody {
	return &RequestBody{
		Description: desc,
		Required:    required,
	}
}

func (r *RequestBody) WithDesc(desc string) *RequestBody {
	r.Description = desc
	return r
}

func (r *RequestBody) WithRequired(value bool) *RequestBody {
	r.Required = value
	return r
}

func (r *RequestBody) WithContentType(contentType string, mediaType *MediaType) *RequestBody {
	r.AddContent(contentType, mediaType)
	return r
}

type RequestBody struct {
	Reference
	RequestBodyObject
	SpecExtensions
}

func (r RequestBody) MarshalJSON() ([]byte, error) {
	return marshalReference(r.Reference, struct {
		RequestBodyObject
		Extensions map[string]any `json:",embed"`
	}{r.RequestBodyObject, r.SpecExtensions.Extensions})
}

func (r *RequestBody) UnmarshalJSON(data []byte) error {
	var value struct {
		RequestBodyObject
		Extensions map[string]any `json:",embed"`
	}
	found, err := unmarshalReference(data, &r.Reference, &value)
	if err != nil || found {
		return err
	}
	r.RequestBodyObject = value.RequestBodyObject
	r.SpecExtensions.Extensions = filterExtensions(value.Extensions)
	return nil
}

type RequestBodyObject struct {
	Description string `json:"description,omitzero"`
	Required    bool   `json:"required,omitzero"`
	WithContent
}

type Position string

const (
	PositionQuery  Position = "query"
	PositionPath   Position = "path"
	PositionHeader Position = "header"
	PositionCookie Position = "cookie"
)

type ParameterStyle string

const (
	// https://tools.ietf.org/html/rfc6570#section-3.2.7
	ParameterStyleMatrix ParameterStyle = "matrix"
	// https://tools.ietf.org/html/rfc6570#section-3.2.5
	ParameterStyleLabel ParameterStyle = "label"
	// https://tools.ietf.org/html/rfc6570#section-3.2.8
	ParameterStyleForm ParameterStyle = "form"
	// for array, csv https://tools.ietf.org/html/rfc6570#section-3.2.2
	ParameterStyleSimple ParameterStyle = "simple"
	// for array, ssv
	ParameterStyleSpaceDelimited ParameterStyle = "spaceDelimited"
	// for array, pipes
	ParameterStylePipeDelimited ParameterStyle = "pipeDelimited"
	// for object
	ParameterStyleDeepObject ParameterStyle = "deepObject"
)
