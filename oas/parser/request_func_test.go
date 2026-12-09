package parser

import (
	"strings"
	"testing"

	"github.com/samuelsih/golib/assert"
)

func TestNewRequestFunc(t *testing.T) {
	tests := []struct {
		name  string
		lines []string
		want  string
	}{
		{name: "empty", want: ""},
		{name: "single line", lines: []string{"return nil"}, want: "return nil"},
		{name: "multiple lines", lines: []string{"if err != nil {", "\treturn err", "}"}, want: "if err != nil {\n\treturn err\n}"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			function := NewRequestFunc(test.lines...)
			assert.Equal(t, function.String(), test.want)
		})
	}
}

func TestRequestCommentFunc(t *testing.T) {
	function := RequestCommentFunc("unsupported type %s", "time.Time")
	assert.Equal(t, function.String(), "// unsupported type time.Time")
}

func TestRequestFuncWriteTo(t *testing.T) {
	tests := []struct {
		name   string
		lines  []string
		indent string
		want   string
	}{
		{
			name:  "no indent",
			lines: []string{"a", "b"},
			want:  "a\nb",
		},
		{
			name:   "indent",
			lines:  []string{"if err != nil {", "\treturn err", "}"},
			indent: "\t",
			want:   "\tif err != nil {\n\t\treturn err\n\t}",
		},
		{
			name:   "empty line",
			lines:  []string{"a", "", "b"},
			indent: "\t",
			want:   "\ta\n\n\tb",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var builder strings.Builder
			NewRequestFunc(test.lines...).WriteTo(&builder, test.indent)
			assert.Equal(t, builder.String(), test.want)
		})
	}
}
