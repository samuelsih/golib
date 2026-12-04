package parser

import (
	"reflect"
	"slices"

	"github.com/samuelsih/golib/reflectx"
)

// TagType is the struct tag key that binds a request field.
type TagType string

const (
	TagTypePath   TagType = "path"
	TagTypeQuery  TagType = "query"
	TagTypeHeader TagType = "header"
	TagTypeCookie TagType = "cookie"
	TagTypeForm   TagType = "form"
	TagTypeParse  TagType = "parse"
)

func (t TagType) String() string {
	return string(t)
}

func (t TagType) IsKnown() bool {
	switch t {
	case TagTypePath, TagTypeQuery, TagTypeHeader, TagTypeCookie, TagTypeForm, TagTypeParse:
		return true
	default:
		return false
	}
}

// Reader returns the oas helper that reads the parameter.
func (t TagType) Reader() (string, bool) {
	switch t {
	case TagTypeHeader:
		return "oas.GetReqHeader", true
	case TagTypeQuery:
		return "oas.QueryParam", true
	case TagTypeCookie:
		return "oas.Cookie", true
	case TagTypeForm:
		return "oas.FormValue", true
	default:
		return "", false
	}
}

// FieldTag is the binding tag of a struct field.
type FieldTag struct {
	Type  TagType
	Value string
}

// ParseFieldTag returns the first binding tag in raw.
func ParseFieldTag(raw string) (FieldTag, bool) {
	if raw == "" {
		return FieldTag{}, false
	}

	field := reflect.StructField{Tag: reflect.StructTag(raw)}

	for key := range slices.Values(reflectx.AllTags(field)) {
		typ := TagType(key)
		if !typ.IsKnown() {
			continue
		}

		value, ok := reflectx.GetTagValueAs[string](field, key)
		if !ok {
			continue
		}

		return FieldTag{Type: typ, Value: value}, true
	}

	return FieldTag{}, false
}
