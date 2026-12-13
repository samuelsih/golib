package oas

import (
	"encoding/json/v2"

	"github.com/guregu/null/v6"
)

func NewSchema(tpe Type, fmt string) *Schema {
	return &Schema{
		Type:   tpe,
		Format: fmt,
	}
}

func RefSchemaByRefer(refer Refer) *Schema {
	return &Schema{
		Ref: refer.RefString(),
	}
}

func RefSchema(ref string) *Schema {
	return RefSchemaByRefer(&StringRefer{
		Ref: ref,
	})
}

func Integer() *Schema {
	return NewSchema(TypeInteger, "int32")
}

func Long() *Schema {
	return NewSchema(TypeInteger, "int64")
}

func Float() *Schema {
	return NewSchema(TypeNumber, "float")
}

func Double() *Schema {
	return NewSchema(TypeNumber, "double")
}

func String() *Schema {
	return NewSchema(TypeString, "")
}

func Byte() *Schema {
	return NewSchema(TypeString, "byte")
}

func Binary() *Schema {
	return NewSchema(TypeString, "binary")
}

func Date() *Schema {
	return NewSchema(TypeString, "date")
}

func DateTime() *Schema {
	return NewSchema(TypeString, "date-time")
}

func Password() *Schema {
	return NewSchema(TypeString, "password")
}

func Boolean() *Schema {
	return NewSchema(TypeBoolean, "")
}

func ItemsOf(items *Schema) *Schema {
	return &Schema{
		Type:  TypeArray,
		Items: items,
	}
}

type Props map[string]*Schema

func ObjectOf(props Props, required ...string) *Schema {
	return &Schema{
		Type:       TypeObject,
		Properties: props,
		Required:   required,
	}
}

func MapOf(s *Schema) *Schema {
	return KeyValueOf(nil, s)
}

func KeyValueOf(k *Schema, s *Schema) *Schema {
	return &Schema{
		Type: TypeObject,
		AdditionalProperties: &SchemaOrBool{
			Allows: true,
			Schema: s,
		},
		PropertyNames: k,
	}
}

func AllOf(schemas ...*Schema) *Schema {
	return &Schema{
		AllOf: schemas,
	}
}

func AnyOf(schemas ...*Schema) *Schema {
	return &Schema{
		AnyOf: schemas,
	}
}

func OneOf(schemas ...*Schema) *Schema {
	return &Schema{
		OneOf: schemas,
	}
}

func Not(schema *Schema) *Schema {
	return &Schema{
		Not: schema,
	}
}

type Schema struct {
	Reference
	SchemaObject
	SpecExtensions
}

func (s Schema) MarshalJSON() ([]byte, error) {
	return marshalReference(s.Reference, struct {
		SchemaObject
		Extensions map[string]any `json:",embed"`
	}{s.SchemaObject, s.SpecExtensions.Extensions})
}

func (s *Schema) UnmarshalJSON(data []byte) error {
	var value struct {
		SchemaObject
		Extensions map[string]any `json:",embed"`
	}
	found, err := unmarshalReference(data, &s.Reference, &value)
	if err != nil || found {
		return err
	}
	s.SchemaObject = value.SchemaObject
	s.SpecExtensions.Extensions = filterExtensions(value.Extensions)
	return nil
}

func (s Schema) WithValidation(validation *SchemaValidation) *Schema {
	s.Enum = validation.Enum

	switch s.Type {
	case TypeInteger, TypeNumber:
		s.MultipleOf = validation.MultipleOf
		s.Maximum = validation.Maximum
		s.ExclusiveMaximum = validation.ExclusiveMaximum
		s.Minimum = validation.Minimum
		s.ExclusiveMinimum = validation.ExclusiveMinimum
	case TypeString:
		s.MaxLength = validation.MaxLength
		s.MinLength = validation.MinLength
		s.Pattern = validation.Pattern
	case TypeArray:
		s.MaxItems = validation.MaxItems
		s.MinItems = validation.MinItems
		s.UniqueItems = validation.UniqueItems
	case TypeObject:
		s.MaxProperties = validation.MaxProperties
		s.MinProperties = validation.MinProperties
		if len(s.Properties) > 0 {
			s.Required = validation.Required
		}
	}
	return &s
}

func (s *Schema) SetProperty(name string, propSchema *Schema, required bool) {
	if s.Type != TypeObject {
		return
	}
	if s.Properties == nil {
		s.Properties = make(map[string]*Schema)
	}
	s.Properties[name] = propSchema
	if required {
		s.Required = append(s.Required, name)
	}
}

func (s Schema) WithDesc(desc string) *Schema {
	s.Description = desc
	return &s
}

func (s Schema) WithTitle(title string) *Schema {
	s.Title = title
	return &s
}

func (s Schema) WithDiscriminator(discriminator *Discriminator) *Schema {
	s.Discriminator = null.ValueFromPtr(discriminator)
	return &s
}

type SchemaValidation struct {
	// numbers
	MultipleOf       null.Float `json:"multipleOf,omitzero"`
	Maximum          null.Float `json:"maximum,omitzero"`
	ExclusiveMaximum bool       `json:"exclusiveMaximum,omitzero"`
	Minimum          null.Float `json:"minimum,omitzero"`
	ExclusiveMinimum bool       `json:"exclusiveMinimum,omitzero"`

	// string
	MaxLength null.Value[uint64] `json:"maxLength,omitzero"`
	MinLength null.Value[uint64] `json:"minLength,omitzero"`
	Pattern   string             `json:"pattern,omitzero"`

	// array
	MaxItems    null.Value[uint64] `json:"maxItems,omitzero"`
	MinItems    null.Value[uint64] `json:"minItems,omitzero"`
	UniqueItems bool               `json:"uniqueItems,omitzero"`

	// object
	MaxProperties null.Value[uint64] `json:"maxProperties,omitzero"`
	MinProperties null.Value[uint64] `json:"minProperties,omitzero"`
	Required      []string           `json:"required,omitzero"`

	// any
	Enum []any `json:"enum,omitzero"`
}

type SchemaObject struct {
	Title string `json:"title,omitzero"`

	Type   Type   `json:"type,omitzero"`
	Format string `json:"format,omitzero"`

	Items                *Schema            `json:"items,omitzero"`
	Properties           map[string]*Schema `json:"properties,omitzero"`
	AdditionalProperties *SchemaOrBool      `json:"additionalProperties,omitzero"`
	PropertyNames        *Schema            `json:"propertyNames,omitzero"`

	SchemaValidation

	AllOf []*Schema `json:"allOf,omitzero"`
	AnyOf []*Schema `json:"anyOf,omitzero"`
	OneOf []*Schema `json:"oneOf,omitzero"`
	Not   *Schema   `json:"not,omitzero"`

	Description string `json:"description,omitzero"`

	Default any `json:"default,omitzero"`

	Nullable      bool                      `json:"nullable,omitzero"`
	Discriminator null.Value[Discriminator] `json:"discriminator,omitzero"`
	ReadOnly      bool                      `json:"readOnly,omitzero"`
	WriteOnly     bool                      `json:"writeOnly,omitzero"`
	XML           null.Value[XML]           `json:"xml,omitzero"`
	ExternalDocs  null.Value[ExternalDoc]   `json:"external_docs,omitzero"`
	Example       any                       `json:"example,omitzero"`
	Deprecated    bool                      `json:"deprecated,omitzero"`
}

type Discriminator struct {
	PropertyName string            `json:"propertyName"`
	Mapping      map[string]string `json:"mapping,omitzero"`
}

type XML struct {
	Name      string `json:"name,omitzero"`
	Namespace string `json:"namespace,omitzero"`
	Prefix    string `json:"prefix,omitzero"`
	Attribute bool   `json:"attribute,omitzero"`
	Wrapped   bool   `json:"wrapped,omitzero"`
}

type Type string

const (
	TypeInteger Type = "integer"
	TypeNumber  Type = "number"
	TypeString  Type = "string"
	TypeBoolean Type = "boolean"

	TypeArray  Type = "array"
	TypeObject Type = "object"
)

type SchemaOrBool struct {
	Allows bool
	Schema *Schema
}

func (s *SchemaOrBool) UnmarshalJSON(data []byte) error {
	s.Allows = true
	if len(data) > 0 && data[0] == '{' {
		var schema Schema
		if err := json.Unmarshal(data, &schema); err != nil {
			return err
		}
		s.Schema = &schema
	}
	return nil
}

func (s *SchemaOrBool) MarshalJSON() ([]byte, error) {
	if s.Schema != nil {
		return json.Marshal(s.Schema, json.Deterministic(true))
	}
	if s.Schema == nil && !s.Allows {
		return []byte("false"), nil
	}
	return []byte("true"), nil
}
