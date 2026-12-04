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
