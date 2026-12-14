package oas

import (
	"net/http"
	"reflect"

	"github.com/guregu/null/v6"
	"github.com/samuelsih/golib/oaspec"
	"github.com/samuelsih/golib/reflectx"
)

// RequestTransformer used by the request data struct to insert from the http.Request.
type RequestTransformer interface {
	Transform(*http.Request) error
}

// ResponseDefiner is implemented by response types that define OpenAPI
// response headers and content.
type ResponseDefiner interface {
	DefineRespSchema(RespSchema)
}

// RespDefinition is a fluent OpenAPI definition for one response header.
// Start it with RespPropDefinition.
type RespDefinition[T any] struct {
	headers         map[string]*oaspec.Header
	name            string
	description     string
	required        bool
	deprecated      bool
	allowEmptyValue bool
	style           oaspec.ParameterStyle
	explode         bool
	allowReserved   bool
	schema          *oaspec.Schema
	defaultValue    null.Value[T]
	examples        map[string]*oaspec.Example
	content         map[string]*oaspec.MediaType
	extensions      map[string]any
}

// RespPropDefinition starts a response header definition. The value fixes the
// definition type, so examples and the default must have the same type.
func RespPropDefinition[T any](_ T) RespDefinition[T] {
	return RespDefinition[T]{
		schema: schemaForType(reflect.TypeFor[T]()),
	}
}

// update writes the definition to its registered header.
func (d RespDefinition[T]) update() {
	if d.headers == nil {
		return
	}

	d.headers[d.name] = d.header()
}

// Description sets the header description.
func (d RespDefinition[T]) Description(value string) RespDefinition[T] {
	d.description = value
	d.update()
	return d
}

// Required sets whether the header is required.
func (d RespDefinition[T]) Required(value bool) RespDefinition[T] {
	d.required = value
	d.update()
	return d
}

// Deprecated sets whether the header is deprecated.
func (d RespDefinition[T]) Deprecated(value bool) RespDefinition[T] {
	d.deprecated = value
	d.update()
	return d
}

// AllowEmptyValue sets whether the header allows an empty value.
func (d RespDefinition[T]) AllowEmptyValue(value bool) RespDefinition[T] {
	d.allowEmptyValue = value
	d.update()
	return d
}

// Style sets the serialization style of the header.
func (d RespDefinition[T]) Style(value oaspec.ParameterStyle) RespDefinition[T] {
	d.style = value
	d.update()
	return d
}

// Explode sets whether arrays and objects generate separate values.
func (d RespDefinition[T]) Explode(value bool) RespDefinition[T] {
	d.explode = value
	d.update()
	return d
}

// AllowReserved sets whether reserved characters are allowed.
func (d RespDefinition[T]) AllowReserved(value bool) RespDefinition[T] {
	d.allowReserved = value
	d.update()
	return d
}

// Schema sets the OpenAPI schema of the header.
func (d RespDefinition[T]) Schema(value *oaspec.Schema) RespDefinition[T] {
	d.schema = value
	d.update()
	return d
}

// Enum sets the allowed values of the header.
func (d RespDefinition[T]) Enum(values ...T) RespDefinition[T] {
	d.schema.Enum = make([]any, len(values))

	for i, value := range values {
		d.schema.Enum[i] = value
	}

	d.update()
	return d
}

// Const sets the constant value of the header.
func (d RespDefinition[T]) Const(value T) RespDefinition[T] {
	d.schema.Const = value
	d.update()
	return d
}

// Type sets the schema type of the header.
func (d RespDefinition[T]) Type(values ...string) RespDefinition[T] {
	d.schema.Type = make(oaspec.Types, len(values))
	for i, value := range values {
		d.schema.Type[i] = oaspec.Type(value)
	}

	d.update()
	return d
}

// MultipleOf sets the multiple-of constraint.
func (d RespDefinition[T]) MultipleOf(value float64) RespDefinition[T] {
	d.schema.MultipleOf = null.FloatFrom(value)
	d.update()
	return d
}

// Maximum sets the maximum value.
func (d RespDefinition[T]) Maximum(value float64) RespDefinition[T] {
	d.schema.Maximum = null.FloatFrom(value)
	d.update()
	return d
}

// ExclusiveMaximum sets the exclusive maximum value.
func (d RespDefinition[T]) ExclusiveMaximum(value float64) RespDefinition[T] {
	d.schema.ExclusiveMaximum = oaspec.ExclusiveNumber(value)
	d.update()
	return d
}

// Minimum sets the minimum value.
func (d RespDefinition[T]) Minimum(value float64) RespDefinition[T] {
	d.schema.Minimum = null.FloatFrom(value)
	d.update()
	return d
}

// ExclusiveMinimum sets the exclusive minimum value.
func (d RespDefinition[T]) ExclusiveMinimum(value float64) RespDefinition[T] {
	d.schema.ExclusiveMinimum = oaspec.ExclusiveNumber(value)
	d.update()
	return d
}

// MaxLength sets the maximum string length.
func (d RespDefinition[T]) MaxLength(value int) RespDefinition[T] {
	d.schema.MaxLength = countValue(value)
	d.update()
	return d
}

// MinLength sets the minimum string length.
func (d RespDefinition[T]) MinLength(value int) RespDefinition[T] {
	d.schema.MinLength = countValue(value)
	d.update()
	return d
}

// Pattern sets the regular expression pattern.
func (d RespDefinition[T]) Pattern(value string) RespDefinition[T] {
	d.schema.Pattern = value
	d.update()
	return d
}

// MaxItems sets the maximum number of array items.
func (d RespDefinition[T]) MaxItems(value int) RespDefinition[T] {
	d.schema.MaxItems = countValue(value)
	d.update()
	return d
}

// MinItems sets the minimum number of array items.
func (d RespDefinition[T]) MinItems(value int) RespDefinition[T] {
	d.schema.MinItems = countValue(value)
	d.update()
	return d
}

// UniqueItems sets whether array items must be unique.
func (d RespDefinition[T]) UniqueItems(value bool) RespDefinition[T] {
	d.schema.UniqueItems = value
	d.update()
	return d
}

// MaxContains sets the maximum number of matching array items.
func (d RespDefinition[T]) MaxContains(value int) RespDefinition[T] {
	d.schema.MaxContains = countValue(value)
	d.update()
	return d
}

// MinContains sets the minimum number of matching array items.
func (d RespDefinition[T]) MinContains(value int) RespDefinition[T] {
	d.schema.MinContains = countValue(value)
	d.update()
	return d
}

// MaxProperties sets the maximum number of object properties.
func (d RespDefinition[T]) MaxProperties(value int) RespDefinition[T] {
	d.schema.MaxProperties = countValue(value)
	d.update()
	return d
}

// MinProperties sets the minimum number of object properties.
func (d RespDefinition[T]) MinProperties(value int) RespDefinition[T] {
	d.schema.MinProperties = countValue(value)
	d.update()
	return d
}

// Format sets the schema format.
func (d RespDefinition[T]) Format(value string) RespDefinition[T] {
	d.schema.Format = value
	d.update()
	return d
}

// Title sets the schema title.
func (d RespDefinition[T]) Title(value string) RespDefinition[T] {
	d.schema.Title = value
	d.update()
	return d
}

// ContentEncoding sets the content encoding.
func (d RespDefinition[T]) ContentEncoding(value string) RespDefinition[T] {
	d.schema.ContentEncoding = value
	d.update()
	return d
}

// ContentMediaType sets the content media type.
func (d RespDefinition[T]) ContentMediaType(value string) RespDefinition[T] {
	d.schema.ContentMediaType = value
	d.update()
	return d
}

// ReadOnly sets whether the header is read-only.
func (d RespDefinition[T]) ReadOnly(value bool) RespDefinition[T] {
	d.schema.ReadOnly = value
	d.update()
	return d
}

// WriteOnly sets whether the header is write-only.
func (d RespDefinition[T]) WriteOnly(value bool) RespDefinition[T] {
	d.schema.WriteOnly = value
	d.update()
	return d
}

// Default sets the default value of the header.
func (d RespDefinition[T]) Default(value T) RespDefinition[T] {
	d.defaultValue = null.ValueFrom(value)
	d.update()
	return d
}

// Example adds one named example to the header.
func (d RespDefinition[T]) Example(name string, value T) RespDefinition[T] {
	d = d.withExample(name, value)
	d.update()
	return d
}

// Examples adds example values to the header.
func (d RespDefinition[T]) Examples(values ...T) RespDefinition[T] {
	for _, value := range values {
		d = d.withExample("", value)
	}

	d.update()
	return d
}

func (d RespDefinition[T]) withExample(name string, value T) RespDefinition[T] {
	if d.examples == nil {
		d.examples = make(map[string]*oaspec.Example)
	}
	if name == "" {
		name = nextExampleName(d.examples)
	}
	d.examples[name] = &oaspec.Example{Value: value}
	return d
}

// Content sets the header content.
func (d RespDefinition[T]) Content(value map[string]*oaspec.MediaType) RespDefinition[T] {
	d.content = value
	d.update()
	return d
}

// Extensions sets vendor extensions on the header.
func (d RespDefinition[T]) Extensions(value map[string]any) RespDefinition[T] {
	d.extensions = value
	d.update()
	return d
}

// header builds the OpenAPI header from the definition.
func (d RespDefinition[T]) header() *oaspec.Header {
	header := &oaspec.Header{}
	header.Description = d.description
	header.Required = d.required
	header.Deprecated = d.deprecated
	header.AllowEmptyValue = d.allowEmptyValue
	header.Style = d.style
	header.Explode = d.explode
	header.AllowReserved = d.allowReserved

	for name, example := range d.examples {
		header.AddExample(name, example)
	}
	for key, value := range d.extensions {
		header.AddExtension(key, value)
	}

	if len(d.content) > 0 {
		for mediaType, content := range d.content {
			header.AddContent(mediaType, content)
		}
		return header
	}

	if d.schema != nil {
		schema := *d.schema
		if d.defaultValue.Valid {
			schema.Default = d.defaultValue.V
		}
		if !isZeroSchema(&schema) {
			header.SetSchema(&schema)
		}
	}

	return header
}

func isZeroSchema(schema *oaspec.Schema) bool {
	if schema == nil {
		return true
	}
	return reflectx.IsEmptyValue(reflect.ValueOf(*schema))
}

// RespSchema collects the response header and content definitions for one
// response type. Build it with NewRespSchema.
type RespSchema struct {
	state *respSchemaState
}

type respSchemaState struct {
	description string
	headers     map[string]*oaspec.Header
	content     map[string]*oaspec.MediaType
}

// NewRespSchema builds the response schema for definer. A nil pointer is
// replaced with a zero value.
func NewRespSchema(definer ResponseDefiner) RespSchema {
	schema := RespSchema{state: &respSchemaState{
		headers: make(map[string]*oaspec.Header),
		content: make(map[string]*oaspec.MediaType),
	}}

	typ := reflectx.Indirect(reflect.TypeOf(definer))
	value := reflect.ValueOf(definer)
	isNilPointer := value.Kind() == reflect.Pointer && value.IsNil()

	if isNilPointer {
		resolved, ok := reflect.TypeAssert[ResponseDefiner](reflect.New(typ))
		if !ok {
			return schema
		}

		definer = resolved
	}

	if definer == nil {
		return schema
	}

	definer.DefineRespSchema(schema)

	return schema
}

// Description sets the response description.
func (r RespSchema) Description(value string) {
	r.state.description = value
}

// Headers registers a response header and returns its definition. Later calls
// on the returned definition update the registered header.
func (r RespSchema) Headers[T any](name string, def RespDefinition[T]) RespDefinition[T] {
	if name == "" {
		return def
	}

	def.headers = r.state.headers
	def.name = name
	def.update()

	return def
}

// Content sets the response body for mediaType.
func (r RespSchema) Content(mediaType string, content *oaspec.MediaType) {
	if mediaType == "" {
		return
	}

	r.state.content[mediaType] = content
}

// ToHeaders returns the response headers as reusable component headers.
func (r RespSchema) ToHeaders() map[string]*oaspec.Header {
	if len(r.state.headers) == 0 {
		return nil
	}

	return r.state.headers
}

// ToResponse builds the OpenAPI response from the defined description, headers,
// and content.
func (r RespSchema) ToResponse() *oaspec.Response {
	response := oaspec.NewResponse(r.state.description)
	if len(r.state.headers) > 0 {
		response.Headers = r.state.headers
	}
	if len(r.state.content) > 0 {
		response.Content = r.state.content
	}
	return response
}
