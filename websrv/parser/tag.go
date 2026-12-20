package parser

import (
	"reflect"
	"strconv"

	"github.com/samuelsih/golib/reflectx"
)

// TagType is the struct tag key that binds a request or response field.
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

// RequestReader returns the websrv helper that reads a request parameter.
func (t TagType) RequestReader() (string, bool) {
	switch t {
	case TagTypeHeader:
		return "httpx.GetReqHeader", true
	case TagTypeQuery:
		return "httpx.QueryParam", true
	case TagTypeCookie:
		return "httpx.Cookie", true
	case TagTypeForm:
		return "httpx.FormValue", true
	default:
		return "", false
	}
}

const (
	timeFormatTag    = "timeFormat"
	timeFormatRawTag = "timeFormatRaw"
)

// FieldTag is the binding tag of a struct field.
type FieldTag struct {
	Type          TagType
	Value         string
	TimeFormat    string
	TimeFormatRaw string
}

// TimeLayout returns the time.Parse layout expression for the tag.
func (t FieldTag) TimeLayout() (string, bool) {
	if t.TimeFormat != "" {
		return t.TimeFormat, true
	}

	if t.TimeFormatRaw != "" {
		return strconv.Quote(t.TimeFormatRaw), true
	}

	return "", false
}

// ParseFieldTag returns the first binding tag in raw.
func ParseFieldTag(raw string) (FieldTag, bool) {
	if raw == "" {
		return FieldTag{}, false
	}

	field := reflect.StructField{Tag: reflect.StructTag(raw)}
	var tag FieldTag

	for _, key := range reflectx.AllTags(field) {
		typ := TagType(key)
		if !typ.IsKnown() {
			continue
		}

		value, ok := reflectx.GetTagValueAs[string](field, key)
		if !ok {
			continue
		}

		tag.Type = typ
		tag.Value = value
		break
	}

	if tag.Type == "" {
		return FieldTag{}, false
	}

	if format, ok := reflectx.GetTagValueAs[string](field, timeFormatTag); ok {
		tag.TimeFormat = format
	}

	if format, ok := reflectx.GetTagValueAs[string](field, timeFormatRawTag); ok {
		tag.TimeFormatRaw = format
	}

	return tag, true
}
