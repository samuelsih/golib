package oas

import (
	"fmt"
	"net/http"
	"reflect"

	"github.com/guregu/null/v6"
	"github.com/samuelsih/golib/reflectx"
)

// Transformer used by the request data struct to insert from the http.Request.
type Transformer interface {
	Transform(*http.Request) error
}

// ComponentDefiner is implemented by request structs that define OpenAPI
// properties for their tagged fields.
type ComponentDefiner interface {
	DefineReqSchema(ReqSchema)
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
	Definition Definition[T]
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

	examples := make(map[string]OARefT[OAExample], len(p.Definition.examples))
	for i, example := range p.Definition.examples {
		name := example.Name
		if name == "" {
			name = fmt.Sprintf("example%d", i+1)
		}

		examples[name] = OARefT[OAExample]{Value: &OAExample{
			Summary:       example.Summary,
			Description:   example.Description,
			Value:         example.Value,
			ExternalValue: example.ExternalValue,
		}}
	}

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

	if len(parameter.Examples) == 0 {
		parameter.Examples = nil
	}

	if len(parameter.Content) == 0 && !reflectx.IsEmptyValue(reflect.ValueOf(schema)) {
		parameter.Schema = OARefT[OASchema]{Value: &schema}
	}

	return OARefT[OAParameter]{Value: &parameter}
}

// Definition is a fluent OpenAPI definition for one request property.
// Start it with PropDefinition.
type Definition[T any] struct {
	field           T
	summary         string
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

// PropDefinition starts a property definition for field. The field value fixes
// the definition type, so examples and the default must have the same type.
func PropDefinition[T any](field T) Definition[T] {
	return Definition[T]{field: field}
}

// Summary sets the property summary.
func (d Definition[T]) Summary(value string) Definition[T] {
	d.summary = value
	return d
}

// Description sets the property description.
func (d Definition[T]) Description(value string) Definition[T] {
	d.description = value
	return d
}

// Required sets whether the property is required.
func (d Definition[T]) Required(value bool) Definition[T] {
	d.required = value
	return d
}

// Deprecated sets whether the property is deprecated.
func (d Definition[T]) Deprecated(value bool) Definition[T] {
	d.deprecated = value
	d.schema.Deprecated = value
	return d
}

// AllowEmptyValue sets whether the property allows an empty value.
func (d Definition[T]) AllowEmptyValue(value bool) Definition[T] {
	d.allowEmptyValue = value
	return d
}

// Style sets the serialization style of the property.
func (d Definition[T]) Style(value OAParameterStyle) Definition[T] {
	d.style = value
	return d
}

// Explode sets whether arrays and objects generate separate parameters.
func (d Definition[T]) Explode(value bool) Definition[T] {
	d.explode = null.BoolFrom(value)
	return d
}

// AllowReserved sets whether reserved characters are allowed.
func (d Definition[T]) AllowReserved(value bool) Definition[T] {
	d.allowReserved = value
	return d
}

// Schema sets the OpenAPI schema of the property.
func (d Definition[T]) Schema(value OASchema) Definition[T] {
	d.schema = value
	return d
}

// Enum sets the allowed values of the property.
func (d Definition[T]) Enum(values ...T) Definition[T] {
	d.schema.Enum = make([]any, len(values))

	for i, value := range values {
		d.schema.Enum[i] = value
	}

	return d
}

// Const sets the constant value of the property.
func (d Definition[T]) Const(value T) Definition[T] {
	d.schema.Const = value
	return d
}

// Type sets the schema type of the property.
func (d Definition[T]) Type(values ...string) Definition[T] {
	d.schema.Type = OAStrings(values)
	return d
}

// MultipleOf sets the multiple-of constraint.
func (d Definition[T]) MultipleOf(value float64) Definition[T] {
	d.schema.MultipleOf = null.FloatFrom(value)
	return d
}

// Maximum sets the maximum value.
func (d Definition[T]) Maximum(value float64) Definition[T] {
	d.schema.Maximum = null.FloatFrom(value)
	return d
}

// ExclusiveMaximum sets the exclusive maximum value.
func (d Definition[T]) ExclusiveMaximum(value float64) Definition[T] {
	d.schema.ExclusiveMaximum = null.FloatFrom(value)
	return d
}

// Minimum sets the minimum value.
func (d Definition[T]) Minimum(value float64) Definition[T] {
	d.schema.Minimum = null.FloatFrom(value)
	return d
}

// ExclusiveMinimum sets the exclusive minimum value.
func (d Definition[T]) ExclusiveMinimum(value float64) Definition[T] {
	d.schema.ExclusiveMinimum = null.FloatFrom(value)
	return d
}

// MaxLength sets the maximum string length.
func (d Definition[T]) MaxLength(value int) Definition[T] {
	d.schema.MaxLength = null.IntFrom(int64(value))
	return d
}

// MinLength sets the minimum string length.
func (d Definition[T]) MinLength(value int) Definition[T] {
	d.schema.MinLength = null.IntFrom(int64(value))
	return d
}

// Pattern sets the regular expression pattern.
func (d Definition[T]) Pattern(value string) Definition[T] {
	d.schema.Pattern = value
	return d
}

// MaxItems sets the maximum number of array items.
func (d Definition[T]) MaxItems(value int) Definition[T] {
	d.schema.MaxItems = null.IntFrom(int64(value))
	return d
}

// MinItems sets the minimum number of array items.
func (d Definition[T]) MinItems(value int) Definition[T] {
	d.schema.MinItems = null.IntFrom(int64(value))
	return d
}

// UniqueItems sets whether array items must be unique.
func (d Definition[T]) UniqueItems(value bool) Definition[T] {
	d.schema.UniqueItems = value
	return d
}

// MaxContains sets the maximum number of matching array items.
func (d Definition[T]) MaxContains(value int) Definition[T] {
	d.schema.MaxContains = null.IntFrom(int64(value))
	return d
}

// MinContains sets the minimum number of matching array items.
func (d Definition[T]) MinContains(value int) Definition[T] {
	d.schema.MinContains = null.IntFrom(int64(value))
	return d
}

// MaxProperties sets the maximum number of object properties.
func (d Definition[T]) MaxProperties(value int) Definition[T] {
	d.schema.MaxProperties = null.IntFrom(int64(value))
	return d
}

// MinProperties sets the minimum number of object properties.
func (d Definition[T]) MinProperties(value int) Definition[T] {
	d.schema.MinProperties = null.IntFrom(int64(value))
	return d
}

// Format sets the schema format.
func (d Definition[T]) Format(value string) Definition[T] {
	d.schema.Format = value
	return d
}

// Title sets the schema title.
func (d Definition[T]) Title(value string) Definition[T] {
	d.schema.Title = value
	return d
}

// ContentEncoding sets the content encoding.
func (d Definition[T]) ContentEncoding(value string) Definition[T] {
	d.schema.ContentEncoding = value
	return d
}

// ContentMediaType sets the content media type.
func (d Definition[T]) ContentMediaType(value string) Definition[T] {
	d.schema.ContentMediaType = value
	return d
}

// ReadOnly sets whether the property is read-only.
func (d Definition[T]) ReadOnly(value bool) Definition[T] {
	d.schema.ReadOnly = value
	return d
}

// WriteOnly sets whether the property is write-only.
func (d Definition[T]) WriteOnly(value bool) Definition[T] {
	d.schema.WriteOnly = value
	return d
}

// Default sets the default value of the property.
func (d Definition[T]) Default(value T) Definition[T] {
	d.defaultValue = null.ValueFrom(value)
	return d
}

// Example adds one named example to the property.
func (d Definition[T]) Example(name string, value T) Definition[T] {
	d.examples = append(d.examples, Example[T]{Name: name, Value: value})
	return d
}

// Examples adds example values to the property.
func (d Definition[T]) Examples(values ...T) Definition[T] {
	for _, value := range values {
		d.examples = append(d.examples, Example[T]{Value: value})
	}

	return d
}

// Content sets the property content.
func (d Definition[T]) Content(value map[string]OAMediaType) Definition[T] {
	d.content = value
	return d
}

// Extensions sets vendor extensions on the property.
func (d Definition[T]) Extensions(value map[string]any) Definition[T] {
	d.extensions = value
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
	typ   reflect.Type
	props map[propKey]prop
}

// NewReqSchema builds the request schema for definer. A nil pointer is replaced
// with a zero value; field values are only used to fix the definition types.
func NewReqSchema(definer ComponentDefiner) ReqSchema {
	typ := reflectx.Indirect(reflect.TypeOf(definer))
	schema := ReqSchema{
		typ:   typ,
		props: make(map[propKey]prop),
	}

	if typ == nil || typ.Kind() != reflect.Struct {
		return schema
	}

	if value := reflect.ValueOf(definer); value.Kind() == reflect.Pointer && value.IsNil() {
		resolved, ok := reflect.New(typ).Interface().(ComponentDefiner)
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
func (r ReqSchema) Define[T any](def Definition[T]) {
	binding, ok := r.ResolveField(def.field)
	if ok {
		r.props[propKey{Name: binding.Name, In: binding.In}] = Prop[T]{
			Name:       binding.Name,
			In:         binding.In,
			Definition: def,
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
