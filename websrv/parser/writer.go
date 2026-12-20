package parser

import (
	"fmt"
	"go/ast"
	"go/format"
	goparser "go/parser"
	"go/token"
	"os"
	"sort"
	"strconv"
	"strings"
)

const (
	httpImport   = "net/http"
	timeImport   = "time"
	websrvImport = "github.com/samuelsih/golib/websrv"
	httpxImport  = "github.com/samuelsih/golib/httpx"
)

// WriteGeneratedFunction writes the generated Transform method beneath the
// struct declaration. An existing generated Transform method is replaced.
func (s Struct) WriteGeneratedFunction(funcs []Func) error {
	src, err := os.ReadFile(s.path)
	if err != nil {
		return fmt.Errorf("websrv/parser: read %q: %w", s.path, err)
	}

	fset := token.NewFileSet()
	file, err := goparser.ParseFile(fset, s.path, src, goparser.ParseComments)
	if err != nil {
		return fmt.Errorf("websrv/parser: parse %q: %w", s.path, err)
	}

	typeEnd, ok := TypeDeclarationEnd(file, s.typeName)
	if !ok {
		return fmt.Errorf("websrv/parser: struct %q not found in %q", s.typeName, s.path)
	}

	generated := s.GeneratedCode(funcs)
	edits := FunctionRemovals(file, fset, s.typeName)

	insertAt := AfterLine(src, fset.Position(typeEnd).Offset)
	edits = append(edits, Edit{
		Start: insertAt,
		End:   insertAt,
		Text:  "\n" + generated,
	})

	missing, err := MissingImports(file, generated)
	if err != nil {
		return fmt.Errorf("websrv/parser: %q: %w", s.path, err)
	}

	if len(missing) > 0 {
		at := AfterLine(src, fset.Position(file.Name.End()).Offset)
		edits = append(edits, Edit{
			Start: at,
			End:   at,
			Text:  ImportDeclaration(missing),
		})
	}

	updated := ApplyEdits(src, edits)

	formatted, err := format.Source(updated)
	if err != nil {
		return fmt.Errorf("websrv/parser: format %q: %w", s.path, err)
	}

	info, err := os.Stat(s.path)
	if err != nil {
		return fmt.Errorf("websrv/parser: stat %q: %w", s.path, err)
	}

	if err := os.WriteFile(s.path, formatted, info.Mode().Perm()); err != nil {
		return fmt.Errorf("websrv/parser: write %q: %w", s.path, err)
	}

	return nil
}

// Edit is one text replacement in a source file.
type Edit struct {
	Start int
	End   int
	Text  string
}

// TypeDeclarationEnd returns the end of the declaration that contains name.
func TypeDeclarationEnd(file *ast.File, name string) (token.Pos, bool) {
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}

		for _, item := range gen.Specs {
			spec, ok := item.(*ast.TypeSpec)
			if ok && spec.Name.Name == name {
				return gen.End(), true
			}
		}
	}

	return token.NoPos, false
}

// FunctionRemovals returns edits that remove generated Transform methods.
func FunctionRemovals(file *ast.File, fset *token.FileSet, typeName string) []Edit {
	var edits []Edit

	for _, decl := range file.Decls {
		function, ok := decl.(*ast.FuncDecl)
		if !ok || function.Name.Name != "Transform" || function.Recv == nil {
			continue
		}

		if len(function.Recv.List) != 1 || ReceiverName(function.Recv.List[0].Type) != typeName {
			continue
		}

		start := fset.Position(function.Pos()).Offset
		if function.Doc != nil {
			start = fset.Position(function.Doc.Pos()).Offset
		}

		edits = append(edits, Edit{
			Start: start,
			End:   fset.Position(function.End()).Offset,
		})
	}

	return edits
}

// ReceiverName returns the type name of a method receiver.
func ReceiverName(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.StarExpr:
		return ReceiverName(e.X)
	case *ast.IndexExpr:
		return ReceiverName(e.X)
	case *ast.IndexListExpr:
		return ReceiverName(e.X)
	default:
		return ""
	}
}

// MissingImports returns the imports required by generated code.
func MissingImports(file *ast.File, generated string) ([]string, error) {
	imports := make(map[string]string)

	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}

		name := ""
		if spec.Name != nil {
			name = spec.Name.Name
		} else {
			name = ImportName(path)
		}

		imports[path] = name
	}

	var missing []string

	if name, ok := imports[httpImport]; !ok || name != "http" {
		if ok {
			return nil, fmt.Errorf("import %q has alias %q, want %q", httpImport, name, "http")
		}

		missing = append(missing, httpImport)
	}

	if strings.Contains(generated, "time.") {
		if name, ok := imports[timeImport]; !ok || name != "time" {
			if ok {
				return nil, fmt.Errorf("import %q has alias %q, want %q", timeImport, name, "time")
			}

			missing = append(missing, timeImport)
		}
	}

	if strings.Contains(generated, "websrv.") {
		if name, ok := imports[websrvImport]; !ok || name != "websrv" {
			if ok {
				return nil, fmt.Errorf("import %q has alias %q, want %q", websrvImport, name, "websrv")
			}

			missing = append(missing, websrvImport)
		}
	}

	if strings.Contains(generated, "httpx.") {
		if name, ok := imports[httpxImport]; !ok || name != "httpx" {
			if ok {
				return nil, fmt.Errorf("import %q has alias %q, want %q", httpxImport, name, "httpx")
			}

			missing = append(missing, httpxImport)
		}
	}

	return missing, nil
}

// ImportName returns the default local name of an import path.
func ImportName(path string) string {
	if index := strings.LastIndexByte(path, '/'); index >= 0 {
		return path[index+1:]
	}

	return path
}

// ImportDeclaration returns an import declaration for paths.
func ImportDeclaration(paths []string) string {
	var builder strings.Builder

	builder.WriteByte('\n')

	if len(paths) == 1 {
		fmt.Fprintf(&builder, "import %q\n", paths[0])
	} else {
		builder.WriteString("import (\n")

		for i, path := range paths {
			if i > 0 && IsStdImport(paths[i-1]) && !IsStdImport(path) {
				builder.WriteByte('\n')
			}

			fmt.Fprintf(&builder, "\t%q\n", path)
		}

		builder.WriteString(")\n")
	}

	builder.WriteByte('\n')

	return builder.String()
}

// IsStdImport reports whether path is a standard-library import.
func IsStdImport(path string) bool {
	return !strings.Contains(path, ".")
}

// AfterLine returns the offset just after the line that contains offset.
func AfterLine(src []byte, offset int) int {
	if offset < 0 {
		return 0
	}

	if offset > len(src) {
		return len(src)
	}

	for offset < len(src) && src[offset] != '\n' {
		offset++
	}

	if offset < len(src) {
		offset++
	}

	return offset
}

// ApplyEdits applies edits to src from the end of the file backwards.
func ApplyEdits(src []byte, edits []Edit) []byte {
	sort.SliceStable(edits, func(i, j int) bool {
		if edits[i].Start == edits[j].Start {
			return edits[i].End > edits[j].End
		}

		return edits[i].Start > edits[j].Start
	})

	result := src

	for _, item := range edits {
		next := make([]byte, 0, len(result)-(item.End-item.Start)+len(item.Text))
		next = append(next, result[:item.Start]...)
		next = append(next, item.Text...)
		next = append(next, result[item.End:]...)
		result = next
	}

	return result
}
