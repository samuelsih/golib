package parser

import (
	"fmt"
	"strings"
)

// RequestFunc is one generated request-binding operation.
type RequestFunc struct {
	lines []string
}

// NewRequestFunc returns a generated operation from source lines.
func NewRequestFunc(lines ...string) RequestFunc {
	return RequestFunc{lines: lines}
}

// CommentFunc returns a generated operation that writes a comment.
func CommentFunc(format string, args ...any) RequestFunc {
	return NewRequestFunc(fmt.Sprintf("// "+format, args...))
}

func (f RequestFunc) String() string {
	return strings.Join(f.lines, "\n")
}

func (f RequestFunc) IsZero() bool {
	return len(f.lines) == 0
}

// WriteTo writes the operation with indent before each line.
func (f RequestFunc) WriteTo(b *strings.Builder, indent string) {
	for i, line := range f.lines {
		if i > 0 {
			b.WriteByte('\n')
		}

		if line != "" {
			b.WriteString(indent)
		}

		b.WriteString(line)
	}
}
