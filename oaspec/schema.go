package oaspec

import (
	"bytes"
	"encoding/json/v2"
	"slices"

	"github.com/guregu/null/v6"
)

func NewSchema(tpe Type, format string) *Schema {
	return &Schema{
		Type:   Types{tpe},
		Format: format,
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
		Type:  Types{TypeArray},
		Items: items,
	}
}

type Props map[string]*Schema

func ObjectOf(props Props, required ...string) *Schema {
	return &Schema{
		Type:       Types{TypeObject},
		Properties: props,
		Required:   required,
	}
}

func MapOf(s *Schema) *Schema {
	return KeyValueOf(nil, s)
}

func KeyValueOf(k *Schema, s *Schema) *Schema {
	return &Schema{
		Type: Types{TypeObject},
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
	described := s.SchemaObject
	if described.Description == "" {
		described.Description = s.RefDescription
	}

	if s.Ref == "" {
		return json.Marshal(struct {
			SchemaObject
			Extensions map[string]any `json:",embed"`
		}{described, s.SpecExtensions.Extensions}, json.Deterministic(true))
	}

	return json.Marshal(struct {
		Ref     string `json:"$ref"`
		Summary string `json:"summary,omitzero"`
		SchemaObject
		Extensions map[string]any `json:",embed"`
	}{s.Ref, s.RefSummary, described, s.SpecExtensions.Extensions}, json.Deterministic(true))
}

func (s *Schema) UnmarshalJSON(data []byte) error {
	var value struct {
		Ref     string `json:"$ref"`
		Summary string `json:"summary"`
		SchemaObject
		Extensions map[string]any `json:",embed"`
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}

	s.Reference = Reference{
		Ref:        value.Ref,
		RefSummary: value.Summary,
	}
	s.SchemaObject = value.SchemaObject
	s.SpecExtensions.Extensions = filterExtensions(value.Extensions)
	return nil
}

func (s Schema) WithValidation(validation *SchemaValidation) *Schema {
	s.Enum = validation.Enum
	s.Const = validation.Const

	switch s.Type.base() {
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
		s.MaxContains = validation.MaxContains
		s.MinContains = validation.MinContains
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
	if !s.Type.Has(TypeObject) {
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
	MultipleOf       null.Float     `json:"multipleOf,omitzero"`
	Maximum          null.Float     `json:"maximum,omitzero"`
	ExclusiveMaximum ExclusiveBound `json:"exclusiveMaximum,omitzero"`
	Minimum          null.Float     `json:"minimum,omitzero"`
	ExclusiveMinimum ExclusiveBound `json:"exclusiveMinimum,omitzero"`

	// string
	MaxLength null.Value[uint64] `json:"maxLength,omitzero"`
	MinLength null.Value[uint64] `json:"minLength,omitzero"`
	Pattern   string             `json:"pattern,omitzero"`

	// array
	MaxItems    null.Value[uint64] `json:"maxItems,omitzero"`
	MinItems    null.Value[uint64] `json:"minItems,omitzero"`
	UniqueItems bool               `json:"uniqueItems,omitzero"`
	MaxContains null.Value[uint64] `json:"maxContains,omitzero"`
	MinContains null.Value[uint64] `json:"minContains,omitzero"`

	// object
	MaxProperties null.Value[uint64] `json:"maxProperties,omitzero"`
	MinProperties null.Value[uint64] `json:"minProperties,omitzero"`
	Required      []string           `json:"required,omitzero"`

	// any
	Enum  []any `json:"enum,omitzero"`
	Const any   `json:"const,omitzero"`
}

// ExclusiveBound holds either the OpenAPI 3.0 boolean form or the OpenAPI 3.1
// numeric form of exclusiveMinimum and exclusiveMaximum.
type ExclusiveBound struct {
	kind       uint8
	boolValue  bool
	floatValue null.Float
}

func ExclusiveBool(value bool) ExclusiveBound {
	return ExclusiveBound{kind: 1, boolValue: value}
}

func ExclusiveNumber(value float64) ExclusiveBound {
	return ExclusiveBound{kind: 2, floatValue: null.FloatFrom(value)}
}

func (b ExclusiveBound) IsZero() bool {
	return b.kind == 0
}

func (b ExclusiveBound) MarshalJSON() ([]byte, error) {
	switch b.kind {
	case 1:
		return json.Marshal(b.boolValue)
	case 2:
		return json.Marshal(b.floatValue)
	default:
		return []byte("null"), nil
	}
}

func (b *ExclusiveBound) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		*b = ExclusiveBound{}
		return nil
	}

	if len(trimmed) > 0 && (trimmed[0] == 't' || trimmed[0] == 'f') {
		var value bool
		if err := json.Unmarshal(trimmed, &value); err != nil {
			return err
		}
		*b = ExclusiveBool(value)
		return nil
	}

	var value float64
	if err := json.Unmarshal(trimmed, &value); err != nil {
		return err
	}
	*b = ExclusiveNumber(value)
	return nil
}

type SchemaObject struct {
	ID            string             `json:"$id,omitzero"`
	MetaSchema    string             `json:"$schema,omitzero"`
	Anchor        string             `json:"$anchor,omitzero"`
	DynamicRef    string             `json:"$dynamicRef,omitzero"`
	DynamicAnchor string             `json:"$dynamicAnchor,omitzero"`
	Vocabulary    map[string]bool    `json:"$vocabulary,omitzero"`
	Comment       string             `json:"$comment,omitzero"`
	Defs          map[string]*Schema `json:"$defs,omitzero"`

	Title string `json:"title,omitzero"`

	Type   Types  `json:"type,omitzero"`
	Format string `json:"format,omitzero"`

	Items                 *Schema            `json:"items,omitzero"`
	Properties            map[string]*Schema `json:"properties,omitzero"`
	AdditionalProperties  *SchemaOrBool      `json:"additionalProperties,omitzero"`
	PropertyNames         *Schema            `json:"propertyNames,omitzero"`
	PatternProperties     map[string]*Schema `json:"patternProperties,omitzero"`
	PrefixItems           []*Schema          `json:"prefixItems,omitzero"`
	Contains              *Schema            `json:"contains,omitzero"`
	UnevaluatedItems      *Schema            `json:"unevaluatedItems,omitzero"`
	UnevaluatedProperties *SchemaOrBool      `json:"unevaluatedProperties,omitzero"`

	SchemaValidation

	AllOf            []*Schema          `json:"allOf,omitzero"`
	AnyOf            []*Schema          `json:"anyOf,omitzero"`
	OneOf            []*Schema          `json:"oneOf,omitzero"`
	Not              *Schema            `json:"not,omitzero"`
	If               *Schema            `json:"if,omitzero"`
	Then             *Schema            `json:"then,omitzero"`
	Else             *Schema            `json:"else,omitzero"`
	DependentSchemas map[string]*Schema `json:"dependentSchemas,omitzero"`

	Description string `json:"description,omitzero"`

	Default any `json:"default,omitzero"`

	ContentEncoding  string  `json:"contentEncoding,omitzero"`
	ContentMediaType string  `json:"contentMediaType,omitzero"`
	ContentSchema    *Schema `json:"contentSchema,omitzero"`

	Nullable          bool                      `json:"nullable,omitzero"`
	Discriminator     null.Value[Discriminator] `json:"discriminator,omitzero"`
	ReadOnly          bool                      `json:"readOnly,omitzero"`
	WriteOnly         bool                      `json:"writeOnly,omitzero"`
	XML               null.Value[XML]           `json:"xml,omitzero"`
	ExternalDocs      null.Value[ExternalDoc]   `json:"externalDocs,omitzero"`
	Example           any                       `json:"example,omitzero"`
	Examples          []any                     `json:"examples,omitzero"`
	Deprecated        bool                      `json:"deprecated,omitzero"`
	DependentRequired map[string][]string       `json:"dependentRequired,omitzero"`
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
	TypeNull    Type = "null"

	TypeArray  Type = "array"
	TypeObject Type = "object"
)

// Types holds a single schema type or several schema types.
type Types []Type

func (t Types) IsZero() bool {
	return len(t) == 0
}

func (t Types) Has(value Type) bool {
	return slices.Contains(t, value)
}

func (t Types) base() Type {
	for _, current := range t {
		if current != TypeNull {
			return current
		}
	}
	return ""
}

func (t Types) MarshalJSON() ([]byte, error) {
	switch len(t) {
	case 0:
		return []byte("null"), nil
	case 1:
		return json.Marshal(t[0])
	default:
		return json.Marshal([]Type(t))
	}
}

func (t *Types) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		*t = nil
		return nil
	}

	if len(trimmed) > 0 && trimmed[0] == '"' {
		var one Type
		if err := json.Unmarshal(trimmed, &one); err != nil {
			return err
		}
		*t = Types{one}
		return nil
	}

	var many []Type
	if err := json.Unmarshal(trimmed, &many); err != nil {
		return err
	}
	*t = many
	return nil
}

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
