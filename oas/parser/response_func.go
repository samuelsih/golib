package parser

import "strings"

// ResponseFunc is one generated response writing operation.
type ResponseFunc Func

// NewResponseFunc returns a generated response operation from source lines.
func NewResponseFunc(lines ...string) ResponseFunc {
	return ResponseFunc{lines: lines}
}

// ResponseCommentFunc returns a generated response operation that writes a
// comment.
func ResponseCommentFunc(format string, args ...any) ResponseFunc {
	return NewResponseFunc(commentLine(format, args...))
}

func (f ResponseFunc) String() string {
	return Func(f).String()
}

func (f ResponseFunc) IsZero() bool {
	return Func(f).IsZero()
}

// WriteTo writes the operation with indent before each line.
func (f ResponseFunc) WriteTo(b *strings.Builder, indent string) {
	Func(f).WriteTo(b, indent)
}
