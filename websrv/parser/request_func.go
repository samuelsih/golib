package parser

import "strings"

// RequestFunc is one generated request binding operation.
type RequestFunc Func

// NewRequestFunc returns a generated request operation from source lines.
func NewRequestFunc(lines ...string) RequestFunc {
	return RequestFunc{lines: lines}
}

// RequestCommentFunc returns a generated request operation that writes a
// comment.
func RequestCommentFunc(format string, args ...any) RequestFunc {
	return NewRequestFunc(commentLine(format, args...))
}

func (f RequestFunc) String() string {
	return Func(f).String()
}

func (f RequestFunc) IsZero() bool {
	return Func(f).IsZero()
}

// WriteTo writes the operation with indent before each line.
func (f RequestFunc) WriteTo(b *strings.Builder, indent string) {
	Func(f).WriteTo(b, indent)
}
