package parser

import (
	"testing"

	"github.com/samuelsih/golib/assert"
)

func TestParseFieldTag(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want FieldTag
		ok   bool
	}{
		{
			name: "path",
			raw:  `path:"target"`,
			want: FieldTag{Type: TagTypePath, Value: "target"},
			ok:   true,
		},
		{
			name: "query",
			raw:  `query:"page"`,
			want: FieldTag{Type: TagTypeQuery, Value: "page"},
			ok:   true,
		},
		{
			name: "header",
			raw:  `header:"authorization"`,
			want: FieldTag{Type: TagTypeHeader, Value: "authorization"},
			ok:   true,
		},
		{
			name: "cookie",
			raw:  `cookie:"session"`,
			want: FieldTag{Type: TagTypeCookie, Value: "session"},
			ok:   true,
		},
		{
			name: "form",
			raw:  `form:"name"`,
			want: FieldTag{Type: TagTypeForm, Value: "name"},
			ok:   true,
		},
		{
			name: "parse",
			raw:  `parse:"json"`,
			want: FieldTag{Type: TagTypeParse, Value: "json"},
			ok:   true,
		},
		{
			name: "query with time format",
			raw:  `query:"created_at" timeFormat:"time.RFC3339"`,
			want: FieldTag{Type: TagTypeQuery, Value: "created_at", TimeFormat: "time.RFC3339"},
			ok:   true,
		},
		{
			name: "cookie with raw time format",
			raw:  `cookie:"session" timeFormatRaw:"2006-01-02"`,
			want: FieldTag{Type: TagTypeCookie, Value: "session", TimeFormatRaw: "2006-01-02"},
			ok:   true,
		},
		{
			name: "both time formats",
			raw:  `query:"at" timeFormat:"time.RFC3339" timeFormatRaw:"2006-01-02"`,
			want: FieldTag{Type: TagTypeQuery, Value: "at", TimeFormat: "time.RFC3339", TimeFormatRaw: "2006-01-02"},
			ok:   true,
		},
		{
			name: "time format without binding tag",
			raw:  `timeFormat:"time.RFC3339"`,
			want: FieldTag{},
		},
		{
			name: "skip unsupported tags",
			raw:  `json:"name" validate:"required" query:"page"`,
			want: FieldTag{Type: TagTypeQuery, Value: "page"},
			ok:   true,
		},
		{
			name: "first binding tag wins",
			raw:  `query:"page" path:"target"`,
			want: FieldTag{Type: TagTypeQuery, Value: "page"},
			ok:   true,
		},
		{
			name: "empty value",
			raw:  `query:""`,
			want: FieldTag{Type: TagTypeQuery, Value: ""},
			ok:   true,
		},
		{
			name: "unsupported only",
			raw:  `json:"name"`,
			want: FieldTag{},
		},
		{
			name: "empty tag",
			raw:  "",
			want: FieldTag{},
		},
		{
			name: "malformed tag",
			raw:  `query:"unterminated`,
			want: FieldTag{},
		},
		{
			name: "malformed missing quotes",
			raw:  `query:page`,
			want: FieldTag{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tag, ok := ParseFieldTag(test.raw)
			assert.Equal(t, ok, test.ok)
			assert.Equal(t, tag, test.want)
		})
	}
}

func TestFieldTagTimeLayout(t *testing.T) {
	tests := []struct {
		name string
		tag  FieldTag
		want string
		ok   bool
	}{
		{name: "missing"},
		{
			name: "time constant",
			tag:  FieldTag{TimeFormat: "time.RFC3339"},
			want: "time.RFC3339",
			ok:   true,
		},
		{
			name: "local constant",
			tag:  FieldTag{TimeFormat: "layout"},
			want: "layout",
			ok:   true,
		},
		{
			name: "raw layout",
			tag:  FieldTag{TimeFormatRaw: "2006-01-02"},
			want: `"2006-01-02"`,
			ok:   true,
		},
		{
			name: "time format wins",
			tag:  FieldTag{TimeFormat: "time.RFC3339", TimeFormatRaw: "2006-01-02"},
			want: "time.RFC3339",
			ok:   true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			layout, ok := test.tag.TimeLayout()
			assert.Equal(t, ok, test.ok)
			assert.Equal(t, layout, test.want)
		})
	}
}
