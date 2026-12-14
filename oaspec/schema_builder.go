package oaspec

import "github.com/guregu/null/v6"

func (s Schema) WithTypes(types ...Type) *Schema {
	s.Type = Types(types)
	return &s
}

func (s Schema) WithFormat(format string) *Schema {
	s.Format = format
	return &s
}

func (s Schema) WithNullable(value bool) *Schema {
	s.Nullable = value
	return &s
}

func (s Schema) WithDefault(value any) *Schema {
	s.Default = value
	return &s
}

func (s Schema) WithExample(value any) *Schema {
	s.Example = value
	return &s
}

func (s Schema) WithExamples(values ...any) *Schema {
	s.Examples = values
	return &s
}

func (s Schema) WithEnum(values ...any) *Schema {
	s.Enum = values
	return &s
}

func (s Schema) WithConst(value any) *Schema {
	s.Const = value
	return &s
}

func (s Schema) WithDeprecated(value bool) *Schema {
	s.Deprecated = value
	return &s
}

func (s Schema) WithReadOnly(value bool) *Schema {
	s.ReadOnly = value
	return &s
}

func (s Schema) WithWriteOnly(value bool) *Schema {
	s.WriteOnly = value
	return &s
}

func (s Schema) WithContentEncoding(value string) *Schema {
	s.ContentEncoding = value
	return &s
}

func (s Schema) WithContentMediaType(value string) *Schema {
	s.ContentMediaType = value
	return &s
}

func (s Schema) WithContentSchema(schema *Schema) *Schema {
	s.ContentSchema = schema
	return &s
}

func (s Schema) WithMinimum(value float64) *Schema {
	s.Minimum = null.FloatFrom(value)
	return &s
}

func (s Schema) WithMaximum(value float64) *Schema {
	s.Maximum = null.FloatFrom(value)
	return &s
}

func (s Schema) WithExclusiveMinimum(value float64) *Schema {
	s.ExclusiveMinimum = ExclusiveNumber(value)
	return &s
}

func (s Schema) WithExclusiveMaximum(value float64) *Schema {
	s.ExclusiveMaximum = ExclusiveNumber(value)
	return &s
}

func (s Schema) WithMultipleOf(value float64) *Schema {
	s.MultipleOf = null.FloatFrom(value)
	return &s
}

func (s Schema) WithMinLength(value int) *Schema {
	s.MinLength = intValue(value)
	return &s
}

func (s Schema) WithMaxLength(value int) *Schema {
	s.MaxLength = intValue(value)
	return &s
}

func (s Schema) WithPattern(value string) *Schema {
	s.Pattern = value
	return &s
}

func (s Schema) WithMinItems(value int) *Schema {
	s.MinItems = intValue(value)
	return &s
}

func (s Schema) WithMaxItems(value int) *Schema {
	s.MaxItems = intValue(value)
	return &s
}

func (s Schema) WithUniqueItems(value bool) *Schema {
	s.UniqueItems = value
	return &s
}

func (s Schema) WithMinContains(value int) *Schema {
	s.MinContains = intValue(value)
	return &s
}

func (s Schema) WithMaxContains(value int) *Schema {
	s.MaxContains = intValue(value)
	return &s
}

func (s Schema) WithMinProperties(value int) *Schema {
	s.MinProperties = intValue(value)
	return &s
}

func (s Schema) WithMaxProperties(value int) *Schema {
	s.MaxProperties = intValue(value)
	return &s
}

func (s Schema) WithRequired(names ...string) *Schema {
	s.Required = append(s.Required, names...)
	return &s
}

func (s Schema) WithItems(items *Schema) *Schema {
	s.Items = items
	return &s
}

func (s Schema) WithAdditionalProperties(schema *Schema) *Schema {
	s.AdditionalProperties = &SchemaOrBool{Allows: true, Schema: schema}
	return &s
}

func (s Schema) WithPropertyNames(schema *Schema) *Schema {
	s.PropertyNames = schema
	return &s
}

func intValue(value int) null.Value[uint64] {
	if value < 0 {
		return null.Value[uint64]{}
	}
	return null.ValueFrom(uint64(value))
}
