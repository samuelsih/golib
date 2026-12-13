package oas

import (
	"encoding"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"time"

	"github.com/guregu/null/v6"
	"github.com/samuelsih/golib/reflectx"
	"github.com/samuelsih/golib/slicex"
)

// RequestTransformer used by the request data struct to insert from the http.Request.
type RequestTransformer interface {
	Transform(*http.Request) error
}

// RequestDefiner is implemented by request structs that define OpenAPI
// properties for their tagged fields.
type RequestDefiner interface {
	DefineReqSchema(ReqSchema)
}

// ResponseDefiner is implemented by response types that define OpenAPI
// response headers and content.
type ResponseDefiner interface {
	DefineRespSchema(RespSchema)
}

// FieldBinding is the OpenAPI name and location of a struct field.
type FieldBinding struct {
	Name string
	In   OAParameterIn
}

// Prop is one defined request property.
type Prop[T any] struct {
	Name       string
	In         OAParameterIn
	Definition ReqDefinition[T]
}

type prop interface {
	componentKey() string
	parameter() OARefT[OAParameter]
}

func (p Prop[T]) componentKey() string {
	return string(p.In) + "." + p.Name
}

func (p Prop[T]) parameter() OARefT[OAParameter] {
	schema := p.Definition.schema
	if p.Definition.defaultValue.Valid {
		schema.Default = p.Definition.defaultValue.V
	}

	examples := exampleRefs(p.Definition.examples)

	parameter := OAParameter{
		Name:            p.Name,
		In:              p.In,
		Description:     p.Definition.description,
		Required:        p.Definition.required || p.In == OAParameterInPath,
		Deprecated:      p.Definition.deprecated,
		AllowEmptyValue: p.Definition.allowEmptyValue,
		Style:           p.Definition.style,
		Explode:         p.Definition.explode,
		AllowReserved:   p.Definition.allowReserved,
		Examples:        examples,
		Content:         p.Definition.content,
		Extensions:      p.Definition.extensions,
	}

	if len(parameter.Content) == 0 && !reflectx.IsEmptyValue(reflect.ValueOf(schema)) {
		parameter.Schema = OARefT[OASchema]{Value: &schema}
	}

	return OARefT[OAParameter]{Value: &parameter}
}

// exampleRefs converts property examples to OpenAPI example objects.
func exampleRefs[T any](examples []Example[T]) map[string]OARefT[OAExample] {
	if len(examples) == 0 {
		return nil
	}

	refs := make(map[string]OARefT[OAExample], len(examples))

	for i, example := range examples {
		name := example.Name
		if name == "" {
			name = fmt.Sprintf("example%d", i+1)
		}

		refs[name] = OARefT[OAExample]{Value: &OAExample{
			Summary:       example.Summary,
			Description:   example.Description,
			Value:         example.Value,
			ExternalValue: example.ExternalValue,
		}}
	}

	return refs
}

// ReqDefinition is a fluent OpenAPI definition for one request property.
// Start it with ReqPropDefinition.
type ReqDefinition[T any] struct {
	field           T
	description     string
	required        bool
	deprecated      bool
	allowEmptyValue bool
	style           OAParameterStyle
	explode         null.Bool
	allowReserved   bool
	schema          OASchema
	defaultValue    null.Value[T]
	examples        []Example[T]
	content         map[string]OAMediaType
	extensions      map[string]any
}

// ReqPropDefinition starts a property definition for field. The field value fixes
// the definition type, so examples and the default must have the same type.
func ReqPropDefinition[T any](field T) ReqDefinition[T] {
	return ReqDefinition[T]{
		field:  field,
		schema: typeSchema(reflect.TypeFor[T]()),
	}
}

// Description sets the property description.
func (d ReqDefinition[T]) Description(value string) ReqDefinition[T] {
	d.description = value
	return d
}

// Required sets whether the property is required.
func (d ReqDefinition[T]) Required(value bool) ReqDefinition[T] {
	d.required = value
	return d
}

// Deprecated sets whether the property is deprecated.
func (d ReqDefinition[T]) Deprecated(value bool) ReqDefinition[T] {
	d.deprecated = value
	d.schema.Deprecated = value
	return d
}

// AllowEmptyValue sets whether the property allows an empty value.
func (d ReqDefinition[T]) AllowEmptyValue(value bool) ReqDefinition[T] {
	d.allowEmptyValue = value
	return d
}

// Style sets the serialization style of the property.
func (d ReqDefinition[T]) Style(value OAParameterStyle) ReqDefinition[T] {
	d.style = value
	return d
}

// Explode sets whether arrays and objects generate separate parameters.
func (d ReqDefinition[T]) Explode(value bool) ReqDefinition[T] {
	d.explode = null.BoolFrom(value)
	return d
}

// AllowReserved sets whether reserved characters are allowed.
func (d ReqDefinition[T]) AllowReserved(value bool) ReqDefinition[T] {
	d.allowReserved = value
	return d
}

// Schema sets the OpenAPI schema of the property.
func (d ReqDefinition[T]) Schema(value OASchema) ReqDefinition[T] {
	d.schema = value
	return d
}

// Enum sets the allowed values of the property.
func (d ReqDefinition[T]) Enum(values ...T) ReqDefinition[T] {
	d.schema.Enum = make([]any, len(values))

	for i, value := range values {
		d.schema.Enum[i] = value
	}

	return d
}

// Const sets the constant value of the property.
func (d ReqDefinition[T]) Const(value T) ReqDefinition[T] {
	d.schema.Const = value
	return d
}

// Type sets the schema type of the property.
func (d ReqDefinition[T]) Type(values ...string) ReqDefinition[T] {
	d.schema.Type = OAStrings(values)
	return d
}

// MultipleOf sets the multiple-of constraint.
func (d ReqDefinition[T]) MultipleOf(value float64) ReqDefinition[T] {
	d.schema.MultipleOf = null.FloatFrom(value)
	return d
}

// Maximum sets the maximum value.
func (d ReqDefinition[T]) Maximum(value float64) ReqDefinition[T] {
	d.schema.Maximum = null.FloatFrom(value)
	return d
}

// ExclusiveMaximum sets the exclusive maximum value.
func (d ReqDefinition[T]) ExclusiveMaximum(value float64) ReqDefinition[T] {
	d.schema.ExclusiveMaximum = null.FloatFrom(value)
	return d
}

// Minimum sets the minimum value.
func (d ReqDefinition[T]) Minimum(value float64) ReqDefinition[T] {
	d.schema.Minimum = null.FloatFrom(value)
	return d
}

// ExclusiveMinimum sets the exclusive minimum value.
func (d ReqDefinition[T]) ExclusiveMinimum(value float64) ReqDefinition[T] {
	d.schema.ExclusiveMinimum = null.FloatFrom(value)
	return d
}

// MaxLength sets the maximum string length.
func (d ReqDefinition[T]) MaxLength(value int) ReqDefinition[T] {
	d.schema.MaxLength = null.IntFrom(int64(value))
	return d
}

// MinLength sets the minimum string length.
func (d ReqDefinition[T]) MinLength(value int) ReqDefinition[T] {
	d.schema.MinLength = null.IntFrom(int64(value))
	return d
}

// Pattern sets the regular expression pattern.
func (d ReqDefinition[T]) Pattern(value string) ReqDefinition[T] {
	d.schema.Pattern = value
	return d
}

// MaxItems sets the maximum number of array items.
func (d ReqDefinition[T]) MaxItems(value int) ReqDefinition[T] {
	d.schema.MaxItems = null.IntFrom(int64(value))
	return d
}

// MinItems sets the minimum number of array items.
func (d ReqDefinition[T]) MinItems(value int) ReqDefinition[T] {
	d.schema.MinItems = null.IntFrom(int64(value))
	return d
}

// UniqueItems sets whether array items must be unique.
func (d ReqDefinition[T]) UniqueItems(value bool) ReqDefinition[T] {
	d.schema.UniqueItems = value
	return d
}

// MaxContains sets the maximum number of matching array items.
func (d ReqDefinition[T]) MaxContains(value int) ReqDefinition[T] {
	d.schema.MaxContains = null.IntFrom(int64(value))
	return d
}

// MinContains sets the minimum number of matching array items.
func (d ReqDefinition[T]) MinContains(value int) ReqDefinition[T] {
	d.schema.MinContains = null.IntFrom(int64(value))
	return d
}

// MaxProperties sets the maximum number of object properties.
func (d ReqDefinition[T]) MaxProperties(value int) ReqDefinition[T] {
	d.schema.MaxProperties = null.IntFrom(int64(value))
	return d
}

// MinProperties sets the minimum number of object properties.
func (d ReqDefinition[T]) MinProperties(value int) ReqDefinition[T] {
	d.schema.MinProperties = null.IntFrom(int64(value))
	return d
}

// Format sets the schema format.
func (d ReqDefinition[T]) Format(value string) ReqDefinition[T] {
	d.schema.Format = value
	return d
}

// Title sets the schema title.
func (d ReqDefinition[T]) Title(value string) ReqDefinition[T] {
	d.schema.Title = value
	return d
}

// ContentEncoding sets the content encoding.
func (d ReqDefinition[T]) ContentEncoding(value string) ReqDefinition[T] {
	d.schema.ContentEncoding = value
	return d
}

// ContentMediaType sets the content media type.
func (d ReqDefinition[T]) ContentMediaType(value string) ReqDefinition[T] {
	d.schema.ContentMediaType = value
	return d
}

// ReadOnly sets whether the property is read-only.
func (d ReqDefinition[T]) ReadOnly(value bool) ReqDefinition[T] {
	d.schema.ReadOnly = value
	return d
}

// WriteOnly sets whether the property is write-only.
func (d ReqDefinition[T]) WriteOnly(value bool) ReqDefinition[T] {
	d.schema.WriteOnly = value
	return d
}

// Default sets the default value of the property.
func (d ReqDefinition[T]) Default(value T) ReqDefinition[T] {
	d.defaultValue = null.ValueFrom(value)
	return d
}

// Example adds one named example to the property.
func (d ReqDefinition[T]) Example(name string, value T) ReqDefinition[T] {
	d.examples = append(d.examples, Example[T]{Name: name, Value: value})
	return d
}

// Examples adds example values to the property.
func (d ReqDefinition[T]) Examples(values ...T) ReqDefinition[T] {
	for _, value := range values {
		d.examples = append(d.examples, Example[T]{Value: value})
	}

	return d
}

// Content sets the property content.
func (d ReqDefinition[T]) Content(value map[string]OAMediaType) ReqDefinition[T] {
	d.content = value
	return d
}

// Extensions sets vendor extensions on the property.
func (d ReqDefinition[T]) Extensions(value map[string]any) ReqDefinition[T] {
	d.extensions = value
	return d
}

// RespDefinition is a fluent OpenAPI definition for one response header.
// Start it with RespPropDefinition.
type RespDefinition[T any] struct {
	headers         map[string]OARefT[OAHeader]
	name            string
	description     string
	required        bool
	deprecated      bool
	allowEmptyValue bool
	style           OAParameterStyle
	explode         null.Bool
	allowReserved   bool
	schema          OASchema
	defaultValue    null.Value[T]
	examples        []Example[T]
	content         map[string]OAMediaType
	extensions      map[string]any
}

// RespPropDefinition starts a response header definition. The value fixes the
// definition type, so examples and the default must have the same type.
func RespPropDefinition[T any](_ T) RespDefinition[T] {
	return RespDefinition[T]{
		schema: typeSchema(reflect.TypeFor[T]()),
	}
}

// update writes the definition to its registered header.
func (d RespDefinition[T]) update() {
	if d.headers == nil {
		return
	}

	d.headers[d.name] = headerRef(d)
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
	d.schema.Deprecated = value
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
func (d RespDefinition[T]) Style(value OAParameterStyle) RespDefinition[T] {
	d.style = value
	d.update()
	return d
}

// Explode sets whether arrays and objects generate separate values.
func (d RespDefinition[T]) Explode(value bool) RespDefinition[T] {
	d.explode = null.BoolFrom(value)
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
func (d RespDefinition[T]) Schema(value OASchema) RespDefinition[T] {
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
	d.schema.Type = OAStrings(values)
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
	d.schema.ExclusiveMaximum = null.FloatFrom(value)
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
	d.schema.ExclusiveMinimum = null.FloatFrom(value)
	d.update()
	return d
}

// MaxLength sets the maximum string length.
func (d RespDefinition[T]) MaxLength(value int) RespDefinition[T] {
	d.schema.MaxLength = null.IntFrom(int64(value))
	d.update()
	return d
}

// MinLength sets the minimum string length.
func (d RespDefinition[T]) MinLength(value int) RespDefinition[T] {
	d.schema.MinLength = null.IntFrom(int64(value))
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
	d.schema.MaxItems = null.IntFrom(int64(value))
	d.update()
	return d
}

// MinItems sets the minimum number of array items.
func (d RespDefinition[T]) MinItems(value int) RespDefinition[T] {
	d.schema.MinItems = null.IntFrom(int64(value))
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
	d.schema.MaxContains = null.IntFrom(int64(value))
	d.update()
	return d
}

// MinContains sets the minimum number of matching array items.
func (d RespDefinition[T]) MinContains(value int) RespDefinition[T] {
	d.schema.MinContains = null.IntFrom(int64(value))
	d.update()
	return d
}

// MaxProperties sets the maximum number of object properties.
func (d RespDefinition[T]) MaxProperties(value int) RespDefinition[T] {
	d.schema.MaxProperties = null.IntFrom(int64(value))
	d.update()
	return d
}

// MinProperties sets the minimum number of object properties.
func (d RespDefinition[T]) MinProperties(value int) RespDefinition[T] {
	d.schema.MinProperties = null.IntFrom(int64(value))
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
	d.examples = append(d.examples, Example[T]{Name: name, Value: value})
	d.update()
	return d
}

// Examples adds example values to the header.
func (d RespDefinition[T]) Examples(values ...T) RespDefinition[T] {
	for _, value := range values {
		d.examples = append(d.examples, Example[T]{Value: value})
	}

	d.update()
	return d
}

// Content sets the header content.
func (d RespDefinition[T]) Content(value map[string]OAMediaType) RespDefinition[T] {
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

// Example is one named example value for a property.
type Example[T any] struct {
	Name          string
	Summary       string
	Description   string
	Value         T
	ExternalValue string
}

type propKey struct {
	Name string
	In   OAParameterIn
}

// ReqSchema collects the property definitions for one request struct.
type ReqSchema struct {
	typ       reflect.Type
	props     map[propKey]prop
	body      reqBody
	bodyProps map[string]bodyProperty
}

// NewReqSchema builds the request schema for definer. A nil pointer is replaced
// with a zero value; field values are only used to fix the definition types.
func NewReqSchema(definer RequestDefiner) ReqSchema {
	typ := reflectx.Indirect(reflect.TypeOf(definer))
	schema := ReqSchema{
		typ:       typ,
		props:     make(map[propKey]prop),
		body:      reqBodyFor(typ),
		bodyProps: make(map[string]bodyProperty),
	}

	if typ == nil || typ.Kind() != reflect.Struct {
		return schema
	}

	if value := reflect.ValueOf(definer); value.Kind() == reflect.Pointer && value.IsNil() {
		resolved, ok := reflect.New(typ).Interface().(RequestDefiner)
		if !ok {
			return schema
		}

		definer = resolved
	}

	definer.DefineReqSchema(schema)

	return schema
}

// ResolveField returns the OpenAPI binding of field by matching it to a tagged
// struct field of the request type.
func (r ReqSchema) ResolveField(field any) (FieldBinding, bool) {
	fieldType := reflect.TypeOf(field)
	if fieldType == nil {
		return FieldBinding{}, false
	}

	var binding FieldBinding
	found := false

	reflectx.WalkFields(r.typ, nil, func(field reflect.StructField) {
		if found || field.PkgPath != "" {
			return
		}

		for _, key := range reflectx.AllTags(field) {
			var in OAParameterIn

			switch key {
			case "header":
				in = OAParameterInHeader
			case "query":
				in = OAParameterInQuery
			case "path":
				in = OAParameterInPath
			case "cookie":
				in = OAParameterInCookie
			default:
				continue
			}

			if field.Type != fieldType {
				return
			}

			name, _ := reflectx.GetTagValueAs[string](field, key)
			if name == "" {
				return
			}

			key := propKey{Name: name, In: in}
			if _, used := r.props[key]; used {
				return
			}

			binding = FieldBinding{Name: name, In: in}
			found = true

			return
		}
	})

	return binding, found
}

// Define adds a property definition for field.
func (r ReqSchema) Define[T any](def ReqDefinition[T]) {
	if binding, ok := r.ResolveField(def.field); ok {
		r.props[propKey{Name: binding.Name, In: binding.In}] = Prop[T]{
			Name:       binding.Name,
			In:         binding.In,
			Definition: def,
		}
		return
	}

	if name, ok := r.ResolveBodyField(def.field); ok {
		r.bodyProps[name] = bodyProperty{
			schema:   bodySchema(def),
			required: def.required,
		}
	}
}

func (r ReqSchema) ToParameters() map[string]OARefT[OAParameter] {
	parameters := make(map[string]OARefT[OAParameter], len(r.props))

	for _, property := range r.props {
		parameters[property.componentKey()] = property.parameter()
	}

	return parameters
}

// reqBody is the parsed body field of a request struct.
type reqBody struct {
	typ      reflect.Type
	required bool
}

// reqBodyFor returns the parsed body field of a request struct.
func reqBodyFor(t reflect.Type) reqBody {
	var body reqBody

	reflectx.WalkFields(t, nil, func(field reflect.StructField) {
		if body.typ != nil {
			return
		}

		value, ok := reflectx.GetTagValueAs[string](field, "parse")
		if !ok || value != "json" {
			return
		}

		body = reqBody{
			typ:      reflectx.Indirect(field.Type),
			required: field.Type.Kind() != reflect.Pointer,
		}
	})

	return body
}

type bodyProperty struct {
	schema   OARefT[OASchema]
	required bool
}

func bodySchema[T any](def ReqDefinition[T]) OARefT[OASchema] {
	schema := def.schema
	if def.defaultValue.Valid {
		schema.Default = def.defaultValue.V
	}
	if def.description != "" {
		schema.Description = def.description
	}
	if len(def.examples) > 0 {
		schema.Examples = slicex.Transform(def.examples, func(example Example[T]) any {
			return example.Value
		})
	}

	return OARefT[OASchema]{Value: &schema}
}

// ResolveBodyField returns the JSON property name of a field in the parsed
// request body.
func (r ReqSchema) ResolveBodyField(field any) (string, bool) {
	fieldType := reflect.TypeOf(field)
	if fieldType == nil || r.body.typ == nil {
		return "", false
	}

	var name string

	reflectx.WalkFields(r.body.typ, nil, func(field reflect.StructField) {
		if name != "" || field.Type != fieldType {
			return
		}

		jsonField := reflectx.JSONFieldOf(field)
		if jsonField.Skip || jsonField.Name == "" {
			return
		}
		if _, used := r.bodyProps[jsonField.Name]; used {
			return
		}

		name = jsonField.Name
	})

	return name, name != ""
}

// ToRequestBody builds the request body from the defined body properties.
func (r ReqSchema) ToRequestBody() OARefT[OARequestBody] {
	if r.body.typ == nil || len(r.bodyProps) == 0 {
		return OARefT[OARequestBody]{}
	}

	properties := make(map[string]OARefT[OASchema], len(r.bodyProps))
	required := make([]string, 0, len(r.bodyProps))

	for name, prop := range r.bodyProps {
		properties[name] = prop.schema
		if prop.required {
			required = append(required, name)
		}
	}

	slices.Sort(required)

	schema := OASchema{
		Type:       OAStrings{"object"},
		Properties: properties,
		Required:   required,
	}

	return OARefT[OARequestBody]{Value: &OARequestBody{
		Required: r.body.required,
		Content: map[string]OAMediaType{
			"application/json": {Schema: OARefT[OASchema]{Value: &schema}},
		},
	}}
}

// RespSchema collects the response header and content definitions for one
// response type. Build it with NewRespSchema.
type RespSchema struct {
	state *respSchemaState
}

type respSchemaState struct {
	description string
	headers     map[string]OARefT[OAHeader]
	content     map[string]OAMediaType
}

// NewRespSchema builds the response schema for definer. A nil pointer is
// replaced with a zero value.
func NewRespSchema(definer ResponseDefiner) RespSchema {
	schema := RespSchema{state: &respSchemaState{
		headers: make(map[string]OARefT[OAHeader]),
		content: make(map[string]OAMediaType),
	}}

	typ := reflectx.Indirect(reflect.TypeOf(definer))
	value := reflect.ValueOf(definer)

	if value.Kind() == reflect.Pointer && value.IsNil() {
		resolved, ok := reflect.New(typ).Interface().(ResponseDefiner)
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
func (r RespSchema) Content(mediaType string, content OAMediaType) {
	if mediaType == "" {
		return
	}

	r.state.content[mediaType] = content
}

// ToHeaders returns the response headers as reusable component headers.
func (r RespSchema) ToHeaders() map[string]OARefT[OAHeader] {
	if len(r.state.headers) == 0 {
		return nil
	}

	return r.state.headers
}

// ToResponse builds the OpenAPI response from the defined description, headers,
// and content.
func (r RespSchema) ToResponse() OARefT[OAResponse] {
	return OARefT[OAResponse]{Value: &OAResponse{
		Description: r.state.description,
		Headers:     r.state.headers,
		Content:     r.state.content,
	}}
}

// headerRef builds one reusable OpenAPI header from a property definition.
func headerRef[T any](def RespDefinition[T]) OARefT[OAHeader] {
	schema := def.schema
	if def.defaultValue.Valid {
		schema.Default = def.defaultValue.V
	}

	header := OAHeader{
		Description:     def.description,
		Required:        def.required,
		Deprecated:      def.deprecated,
		AllowEmptyValue: def.allowEmptyValue,
		Style:           def.style,
		Explode:         def.explode,
		AllowReserved:   def.allowReserved,
		Examples:        exampleRefs(def.examples),
		Content:         def.content,
		Extensions:      def.extensions,
	}

	if len(header.Content) == 0 && !reflectx.IsEmptyValue(reflect.ValueOf(schema)) {
		header.Schema = OARefT[OASchema]{Value: &schema}
	}

	return OARefT[OAHeader]{Value: &header}
}

var (
	timeType          = reflect.TypeFor[time.Time]()
	durationType      = reflect.TypeFor[time.Duration]()
	textMarshalerType = reflect.TypeFor[encoding.TextMarshaler]()
)

// typeSchema infers the OpenAPI schema type from a Go type.
func typeSchema(t reflect.Type) OASchema {
	schema := OASchema{}

	nullable := false

	for t.Kind() == reflect.Pointer {
		nullable = true
		t = t.Elem()
	}

	if inner, ok := nullableBase(t); ok {
		nullable = true
		t = inner
	}

	switch {
	case t == timeType:
		schema.Type = OAStrings{"string"}
		schema.Format = "date-time"
	case t == durationType:
		schema.Type = OAStrings{"integer"}
		schema.Format = "int64"
	case t.Implements(textMarshalerType) || reflect.PointerTo(t).Implements(textMarshalerType):
		schema.Type = OAStrings{"string"}
	default:
		switch t.Kind() {
		case reflect.Bool:
			schema.Type = OAStrings{"boolean"}
		case reflect.String:
			schema.Type = OAStrings{"string"}
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			schema.Type = OAStrings{"integer"}
			if t.Kind() == reflect.Int64 || t.Kind() == reflect.Uint64 {
				schema.Format = "int64"
			}
		case reflect.Float32:
			schema.Type = OAStrings{"number"}
			schema.Format = "float"
		case reflect.Float64:
			schema.Type = OAStrings{"number"}
			schema.Format = "double"
		case reflect.Slice, reflect.Array:
			if t.Elem().Kind() == reflect.Uint8 {
				schema.Type = OAStrings{"string"}
				schema.Format = "byte"
				break
			}

			item := typeSchema(t.Elem())
			schema.Type = OAStrings{"array"}
			schema.Items = OARefT[OASchema]{Value: &item}
		case reflect.Map, reflect.Struct:
			schema.Type = OAStrings{"object"}
		}
	}

	if nullable && len(schema.Type) > 0 {
		schema.Type = append(schema.Type, "null")
	}

	return schema
}

// nullableBase reports the value type wrapped by database/sql and guregu/null
// null containers such as null.String or null.Value[T].
func nullableBase(t reflect.Type) (reflect.Type, bool) {
	switch t.PkgPath() {
	case "github.com/guregu/null/v6", "database/sql":
	default:
		return nil, false
	}

	for current := t; current.Kind() == reflect.Struct; {
		var (
			value    reflect.Type
			embedded reflect.Type
			valid    bool
		)

		for f := range current.Fields() {
			switch {
			case f.Name == "Valid" && f.Type.Kind() == reflect.Bool:
				valid = true
			case f.Anonymous:
				embedded = f.Type
			default:
				value = f.Type
			}
		}

		if valid && value != nil {
			return value, true
		}
		if embedded == nil {
			return nil, false
		}

		current = embedded
	}

	return nil, false
}
