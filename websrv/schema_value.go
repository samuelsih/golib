package websrv

import (
	"fmt"

	"github.com/guregu/null/v6"
	"github.com/samuelsih/golib/oaspec"
	"github.com/samuelsih/golib/slicex"
)

// schemaBase implements the OpenAPI schema constraints shared by fields,
// parameters, headers, and other fluent schema types. S is the concrete
// fluent type returned by each method.
type schemaBase[T any, S any] struct {
	schema *oaspec.Schema
	self   S
}

func newSchemaBase[T any, S any](schema *oaspec.Schema, self S) *schemaBase[T, S] {
	return &schemaBase[T, S]{schema: schema, self: self}
}

func (s *schemaBase[T, S]) Nullable() S {
	if s.schema.Ref != "" {
		*s.schema = *withNullableSchema(s.schema)
		return s.self
	}
	if !s.schema.Type.Has(oaspec.TypeNull) {
		s.schema.Type = append(s.schema.Type, oaspec.TypeNull)
	}
	return s.self
}

func (s *schemaBase[T, S]) Default(value T) S {
	s.schema.Default = value
	return s.self
}

func (s *schemaBase[T, S]) Enum(values ...T) S {
	s.schema.Enum = slicex.Transform(values, func(value T) any { return value })
	return s.self
}

func (s *schemaBase[T, S]) Const(value T) S {
	s.schema.Const = value
	return s.self
}

func (s *schemaBase[T, S]) Type(values ...string) S {
	s.schema.Type = oaspec.Types(slicex.Transform(values, func(value string) oaspec.Type {
		return oaspec.Type(value)
	}))
	return s.self
}

func (s *schemaBase[T, S]) Format(value string) S {
	s.schema.Format = value
	return s.self
}

func (s *schemaBase[T, S]) Title(value string) S {
	s.schema.Title = value
	return s.self
}

func (s *schemaBase[T, S]) Minimum(value float64) S {
	s.schema.Minimum = null.FloatFrom(value)
	return s.self
}

func (s *schemaBase[T, S]) Maximum(value float64) S {
	s.schema.Maximum = null.FloatFrom(value)
	return s.self
}

func (s *schemaBase[T, S]) ExclusiveMinimum(value float64) S {
	s.schema.ExclusiveMinimum = oaspec.ExclusiveNumber(value)
	return s.self
}

func (s *schemaBase[T, S]) ExclusiveMaximum(value float64) S {
	s.schema.ExclusiveMaximum = oaspec.ExclusiveNumber(value)
	return s.self
}

func (s *schemaBase[T, S]) MultipleOf(value float64) S {
	s.schema.MultipleOf = null.FloatFrom(value)
	return s.self
}

func (s *schemaBase[T, S]) MinLength(value int) S {
	s.schema.MinLength = countValue(value)
	return s.self
}

func (s *schemaBase[T, S]) MaxLength(value int) S {
	s.schema.MaxLength = countValue(value)
	return s.self
}

func (s *schemaBase[T, S]) Pattern(value string) S {
	s.schema.Pattern = value
	return s.self
}

func (s *schemaBase[T, S]) MinItems(value int) S {
	s.schema.MinItems = countValue(value)
	return s.self
}

func (s *schemaBase[T, S]) MaxItems(value int) S {
	s.schema.MaxItems = countValue(value)
	return s.self
}

func (s *schemaBase[T, S]) UniqueItems(value bool) S {
	s.schema.UniqueItems = value
	return s.self
}

func (s *schemaBase[T, S]) MinContains(value int) S {
	s.schema.MinContains = countValue(value)
	return s.self
}

func (s *schemaBase[T, S]) MaxContains(value int) S {
	s.schema.MaxContains = countValue(value)
	return s.self
}

func (s *schemaBase[T, S]) MinProperties(value int) S {
	s.schema.MinProperties = countValue(value)
	return s.self
}

func (s *schemaBase[T, S]) MaxProperties(value int) S {
	s.schema.MaxProperties = countValue(value)
	return s.self
}

func (s *schemaBase[T, S]) ContentEncoding(value string) S {
	s.schema.ContentEncoding = value
	return s.self
}

func (s *schemaBase[T, S]) ContentMediaType(value string) S {
	s.schema.ContentMediaType = value
	return s.self
}

func (s *schemaBase[T, S]) ReadOnly(value bool) S {
	s.schema.ReadOnly = value
	return s.self
}

func (s *schemaBase[T, S]) WriteOnly(value bool) S {
	s.schema.WriteOnly = value
	return s.self
}

func nextExampleName(examples map[string]*oaspec.Example) string {
	for i := 1; ; i++ {
		name := fmt.Sprintf("example%d", i)
		if _, ok := examples[name]; !ok {
			return name
		}
	}
}
