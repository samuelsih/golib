package oas

import (
	"github.com/samuelsih/golib/oaspec"
	"github.com/samuelsih/golib/slicex"
)

// FieldSchema defines one property of an object schema.
type FieldSchema[T any] struct {
	*schemaBase[T, *FieldSchema[T]]
	parent *oaspec.Schema
	name   string
}

func (f *FieldSchema[T]) Schema(value *oaspec.Schema) *FieldSchema[T] {
	if value != nil {
		*f.schema = *value
	}
	return f
}

func (f *FieldSchema[T]) Description(value string) *FieldSchema[T] {
	f.schema.Description = value
	return f
}

func (f *FieldSchema[T]) Required() *FieldSchema[T] {
	if f.parent != nil {
		f.parent.Required = slicex.Union(f.parent.Required, []string{f.name})
	}
	return f
}

func (f *FieldSchema[T]) Deprecated() *FieldSchema[T] {
	f.schema.Deprecated = true
	return f
}

func (f *FieldSchema[T]) Example(value T) *FieldSchema[T] {
	f.schema.Example = value
	return f
}

func (f *FieldSchema[T]) NamedExample(_ string, value T) *FieldSchema[T] {
	f.schema.Examples = append(f.schema.Examples, value)
	return f
}

func (f *FieldSchema[T]) Examples(values ...T) *FieldSchema[T] {
	for _, value := range values {
		f.schema.Examples = append(f.schema.Examples, value)
	}
	return f
}

func (f *FieldSchema[T]) Extensions(value map[string]any) *FieldSchema[T] {
	for key, item := range value {
		f.schema.AddExtension(key, item)
	}
	return f
}

func newFieldSchema[T any](parent, prop *oaspec.Schema, name string) *FieldSchema[T] {
	field := &FieldSchema[T]{parent: parent, name: name}
	field.schemaBase = newSchemaBase[T, *FieldSchema[T]](prop, field)
	return field
}

func inertField[T any]() *FieldSchema[T] {
	return newFieldSchema[T](nil, &oaspec.Schema{}, "")
}
