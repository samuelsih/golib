package websrv

import (
	"reflect"

	"github.com/samuelsih/golib/reflectx"
)

// structContext pairs a Go struct type with an addressable value of that type.
// It owns field lookup and field-pointer resolution for one request or response.
type structContext struct {
	typ  reflect.Type
	base reflect.Value
}

type fieldBinding struct {
	field reflect.StructField
	value reflect.Value
}

// findTagged finds the first field with a matching tag value. It searches
// embedded structs in declaration order.
func (c structContext) findTagged(tag string, match func(string) bool) (fieldBinding, bool) {
	for i := 0; i < c.typ.NumField(); i++ {
		field := c.typ.Field(i)
		unexported := field.PkgPath != "" && !field.Anonymous
		if unexported {
			continue
		}

		value := c.base.Field(i)
		raw, hasTag := reflectx.GetTagValueAs[string](field, tag)
		matches := hasTag && match(raw)
		if matches {
			return fieldBinding{field: field, value: value}, true
		}

		if !field.Anonymous {
			continue
		}

		child := structContext{typ: field.Type, base: value}
		if child.typ.Kind() == reflect.Pointer {
			if child.base.IsNil() {
				continue
			}
			child.typ = child.typ.Elem()
			child.base = child.base.Elem()
		}

		if child.typ.Kind() == reflect.Struct {
			if found, ok := child.findTagged(tag, match); ok {
				return found, true
			}
		}
	}

	return fieldBinding{}, false
}

// findJSON finds the first non-skipped JSON field with name. Flattened embedded
// structs are searched in place.
func (c structContext) findJSON(name string) (reflect.StructField, bool) {
	var (
		found reflect.StructField
		ok    bool
	)

	reflectx.WalkFields(c.typ, isFlattenedField, func(field reflect.StructField) {
		if ok || field.PkgPath != "" {
			return
		}

		jsonField := reflectx.JSONFieldOf(field)
		if jsonField.Skip || jsonField.Name != name {
			return
		}

		found = field
		ok = true
	})

	return found, ok
}

// pathByPointer returns the field path from the struct base to ptr.
func (c structContext) pathByPointer(ptr uintptr) (fieldPath, bool) {
	addressable := c.base.IsValid() && c.base.CanAddr()
	if !addressable {
		return nil, false
	}

	for i := 0; i < c.typ.NumField(); i++ {
		field := c.typ.Field(i)
		unexported := field.PkgPath != "" && !field.Anonymous
		if unexported {
			continue
		}

		value := c.base.Field(i)
		if !value.CanAddr() {
			continue
		}
		if value.Addr().Pointer() == ptr {
			return fieldPath{{field: field}}, true
		}

		child := structContext{base: value}
		switch value.Kind() {
		case reflect.Struct:
			child.typ = field.Type
			path, ok := child.pathByPointer(ptr)
			if ok {
				return append(fieldPath{{field: field}}, path...), true
			}
		case reflect.Pointer:
			isStructPointer := !value.IsNil() && value.Elem().Kind() == reflect.Struct
			if !isStructPointer {
				continue
			}
			child.typ = field.Type.Elem()
			child.base = value.Elem()
			path, ok := child.pathByPointer(ptr)
			if ok {
				return append(fieldPath{{field: field}}, path...), true
			}
		}
	}

	return nil, false
}

type resolvedField struct {
	field reflect.StructField
}

type fieldPath []resolvedField

func (p fieldPath) last() resolvedField {
	return p[len(p)-1]
}

func (p fieldPath) taggedName(tag string) (string, bool) {
	name, ok := reflectx.GetTagValueAs[string](p.last().field, tag)
	if !ok || name == "" {
		return "", false
	}
	return name, true
}

func isFlattenedField(field reflect.StructField) bool {
	if !field.Anonymous {
		return false
	}

	jsonField := reflectx.JSONFieldOf(field)
	return !jsonField.Skip && jsonField.Name == field.Name &&
		indirectType(field.Type).Kind() == reflect.Struct
}

func jsonPropertyName(field reflect.StructField) (string, bool) {
	jsonField := reflectx.JSONFieldOf(field)
	validName := !jsonField.Skip && jsonField.Name != ""
	if !validName {
		return "", false
	}
	return jsonField.Name, true
}
