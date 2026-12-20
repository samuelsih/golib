package websrv

import (
	"encoding"
	"reflect"
	"time"

	"github.com/guregu/null/v6"
	"github.com/samuelsih/golib/oaspec"
	"github.com/samuelsih/golib/reflectx"
)

var (
	timeType          = reflect.TypeFor[time.Time]()
	durationType      = reflect.TypeFor[time.Duration]()
	textMarshalerType = reflect.TypeFor[encoding.TextMarshaler]()
)

// schemaForType infers an OpenAPI schema from a Go type.
func schemaForType(t reflect.Type) *oaspec.Schema {
	schema := &oaspec.Schema{}

	nullable := false
	for t != nil {
		if t.Kind() != reflect.Pointer {
			break
		}
		nullable = true
		t = t.Elem()
	}
	if t == nil {
		return schema
	}

	if inner, ok := nullableBase(t); ok {
		nullable = true
		t = inner
	}

	implementsText := t.Implements(textMarshalerType) || reflect.PointerTo(t).Implements(textMarshalerType)
	switch {
	case t == timeType:
		schema.Type = oaspec.Types{oaspec.TypeString}
		schema.Format = "date-time"
	case t == durationType:
		schema.Type = oaspec.Types{oaspec.TypeInteger}
		schema.Format = "int64"
	case implementsText:
		schema.Type = oaspec.Types{oaspec.TypeString}
	default:
		switch t.Kind() {
		case reflect.Bool:
			schema.Type = oaspec.Types{oaspec.TypeBoolean}
		case reflect.String:
			schema.Type = oaspec.Types{oaspec.TypeString}
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			schema.Type = oaspec.Types{oaspec.TypeInteger}
			is64Bit := t.Kind() == reflect.Int64 || t.Kind() == reflect.Uint64
			if is64Bit {
				schema.Format = "int64"
			}
		case reflect.Float32:
			schema.Type = oaspec.Types{oaspec.TypeNumber}
			schema.Format = "float"
		case reflect.Float64:
			schema.Type = oaspec.Types{oaspec.TypeNumber}
			schema.Format = "double"
		case reflect.Slice, reflect.Array:
			if t.Elem().Kind() == reflect.Uint8 {
				schema.Type = oaspec.Types{oaspec.TypeString}
				schema.Format = "byte"
				break
			}
			schema.Type = oaspec.Types{oaspec.TypeArray}
			schema.Items = schemaForType(t.Elem())
		case reflect.Map:
			schema.Type = oaspec.Types{oaspec.TypeObject}
			schema.AdditionalProperties = &oaspec.SchemaOrBool{
				Allows: true,
				Schema: schemaForType(t.Elem()),
			}
		case reflect.Struct:
			schema.Type = oaspec.Types{oaspec.TypeObject}
		}
	}

	isNullable := nullable && len(schema.Type) > 0 && !schema.Type.Has(oaspec.TypeNull)
	if isNullable {
		schema.Type = append(schema.Type, oaspec.TypeNull)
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
			isValidField := f.Name == "Valid" && f.Type.Kind() == reflect.Bool
			switch {
			case isValidField:
				valid = true
			case f.Anonymous:
				embedded = f.Type
			default:
				value = f.Type
			}
		}

		hasValue := valid && value != nil
		if hasValue {
			return value, true
		}
		if embedded == nil {
			return nil, false
		}

		current = embedded
	}

	return nil, false
}

func countValue(value int) null.Value[uint64] {
	if value < 0 {
		return null.Value[uint64]{}
	}
	return null.ValueFrom(uint64(value))
}

func withNullableSchema(schema *oaspec.Schema) *oaspec.Schema {
	if schema.Ref != "" {
		ref := *schema
		return &oaspec.Schema{
			AnyOf: []*oaspec.Schema{
				&ref,
				{Type: oaspec.Types{oaspec.TypeNull}},
			},
		}
	}
	if len(schema.Type) == 0 {
		return schema
	}
	if !schema.Type.Has(oaspec.TypeNull) {
		schema.Type = append(schema.Type, oaspec.TypeNull)
	}
	return schema
}

func isZeroSchema(schema *oaspec.Schema) bool {
	return reflectx.IsEmptyValue(reflect.ValueOf(*schema))
}

func indirectType(t reflect.Type) reflect.Type {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t
}
