package parser

import (
	"fmt"
	"strings"
)

// Func is one generated code fragment.
type Func struct {
	lines []string
}

// NewFunc returns a generated code fragment from source lines.
func NewFunc(lines ...string) Func {
	return Func{lines: lines}
}

func (f Func) String() string {
	return strings.Join(f.lines, "\n")
}

func (f Func) IsZero() bool {
	return len(f.lines) == 0
}

// WriteTo writes the function with indent before each line.
func (f Func) WriteTo(b *strings.Builder, indent string) {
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

func commentLine(format string, args ...any) string {
	return fmt.Sprintf("// "+format, args...)
}
