package parser

import (
	"fmt"
	"go/ast"
	"go/types"
	"iter"
	"strconv"
	"strings"

	"github.com/samuelsih/golib/slicex"
)

// StructKind is the kind of Transform method generated for a struct.
type StructKind uint8

const (
	// StructKindRequest binds an *http.Request into the struct.
	StructKindRequest StructKind = iota
	// StructKindResponse writes the struct header and cookie fields to an
	// http.ResponseWriter.
	StructKindResponse
)

// responseTypeNames are the response types declared in response.go. Embedding
// one of them marks a struct as a response struct.
var responseTypeNames = map[string]struct{}{
	"NoopResp":        {},
	"JSONResp":        {},
	"ByteResp":        {},
	"StringResp":      {},
	"HTMLResp":        {},
	"SSEResp":         {},
	"OctetStreamResp": {},
}

// Struct is a struct found in Go source that is used as a request or response.
type Struct struct {
	pkgName  string
	typeName string
	path     string
	fields   []Property
	kind     StructKind
}

// NewStruct reads the relevant fields of the annotated struct spec.
func NewStruct(src Source, file *ast.File, spec *ast.TypeSpec) Struct {
	result := Struct{
		pkgName:  file.Name.Name,
		typeName: spec.Name.Name,
		path:     src.paths[file],
	}

	structType := spec.Type.(*ast.StructType)
	info, pkg := src.TypeInfo(file)

	if isResponseStruct(structType, info) {
		result.kind = StructKindResponse
	}

	for _, field := range structType.Fields.List {
		tag, tagged := FieldTagOf(field)
		typ := info.TypeOf(field.Type)
		value := MakeValueType(typ, field.Type, pkg)

		if result.kind == StructKindResponse {
			if !IsHTTPCookieType(typ) && !(tagged && isResponseTag(tag.Type)) {
				continue
			}
		} else if !tagged {
			continue
		}

		if len(field.Names) == 0 {
			name := EmbeddedFieldName(field.Type)
			if name == "" || name == "_" {
				continue
			}

			result.fields = append(result.fields, NewProperty(name, typ, value, tag))
			continue
		}

		for _, name := range field.Names {
			if name.Name == "_" {
				continue
			}

			result.fields = append(result.fields, NewProperty(name.Name, typ, value, tag))
		}
	}

	return result
}

func isResponseTag(tag TagType) bool {
	return tag == TagTypeHeader || tag == TagTypeCookie
}

// isResponseStruct reports whether structType embeds a response type from
// response.go.
func isResponseStruct(structType *ast.StructType, info *types.Info) bool {
	for _, field := range structType.Fields.List {
		if len(field.Names) != 0 {
			continue
		}

		if _, ok := responseTypeNames[EmbeddedFieldName(field.Type)]; ok {
			return true
		}

		typ := info.TypeOf(field.Type)
		if typ == nil {
			continue
		}

		typ = types.Unalias(typ)

		if pointer, ok := typ.(*types.Pointer); ok {
			typ = types.Unalias(pointer.Elem())
		}

		named, ok := typ.(*types.Named)
		if ok && named.Obj() != nil {
			if _, ok := responseTypeNames[named.Obj().Name()]; ok {
				return true
			}
		}
	}

	return false
}

// FieldTagOf returns the binding tag of field.
func FieldTagOf(field *ast.Field) (FieldTag, bool) {
	if field.Tag == nil {
		return FieldTag{}, false
	}

	raw, err := strconv.Unquote(field.Tag.Value)
	if err != nil {
		return FieldTag{}, false
	}

	return ParseFieldTag(raw)
}

// NewProperty creates a property.
func NewProperty(name string, typ types.Type, value ValueType, tag FieldTag) Property {
	return Property{
		FieldName: name,
		ParamName: tag.Value,
		GoType:    typ,
		tag:       tag,
		value:     value,
	}
}

// EmbeddedFieldName returns the name of an embedded field.
func EmbeddedFieldName(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.StarExpr:
		return EmbeddedFieldName(e.X)
	case *ast.SelectorExpr:
		return e.Sel.Name
	case *ast.IndexExpr:
		return EmbeddedFieldName(e.X)
	case *ast.IndexListExpr:
		return EmbeddedFieldName(e.X)
	default:
		return ""
	}
}

// IsHTTPCookieType reports whether typ, after removing pointers and aliases, is
// http.Cookie.
func IsHTTPCookieType(typ types.Type) bool {
	for typ != nil {
		typ = types.Unalias(typ)

		pointer, ok := typ.(*types.Pointer)
		if !ok {
			break
		}

		typ = pointer.Elem()
	}

	named, ok := typ.(*types.Named)
	if !ok || named.Obj() == nil {
		return false
	}

	obj := named.Obj()

	return obj.Name() == "Cookie" && obj.Pkg() != nil && obj.Pkg().Path() == "net/http"
}

func (s Struct) Name() string {
	return s.typeName
}

func (s Struct) Package() string {
	return s.pkgName
}

func (s Struct) Path() string {
	return s.path
}

// Kind returns the kind of struct that was detected.
func (s Struct) Kind() StructKind {
	return s.kind
}

// IsResponse reports whether the struct is a response struct.
func (s Struct) IsResponse() bool {
	return s.kind == StructKindResponse
}

// Properties iterates over the relevant struct fields in source order.
func (s Struct) Properties() iter.Seq[Property] {
	return func(yield func(Property) bool) {
		for _, property := range s.fields {
			if !yield(property) {
				return
			}
		}
	}
}

// RequestFuncs returns one request binding operation for every relevant field.
func (s Struct) RequestFuncs() []RequestFunc {
	return slicex.Transform(s.fields, func(property Property) RequestFunc {
		return property.RequestFunc()
	})
}

// ResponseFuncs returns one response writing operation for every relevant
// field.
func (s Struct) ResponseFuncs() []ResponseFunc {
	return slicex.Transform(s.fields, func(property Property) ResponseFunc {
		return property.ResponseFunc()
	})
}

// Funcs returns the generated operations for the detected struct kind.
func (s Struct) Funcs() []Func {
	if s.IsResponse() {
		return slicex.Transform(s.ResponseFuncs(), func(function ResponseFunc) Func {
			return Func(function)
		})
	}

	return slicex.Transform(s.RequestFuncs(), func(function RequestFunc) Func {
		return Func(function)
	})
}

// GeneratedCode returns the Transform method source.
func (s Struct) GeneratedCode(funcs []Func) string {
	var code strings.Builder

	if s.IsResponse() {
		code.WriteString("// generated by websrv response parser. DO NOT EDIT.\n")
		fmt.Fprintf(&code, "func (r %s) Transform(w http.ResponseWriter) error {", s.typeName)
	} else {
		code.WriteString("// generated by websrv request parser. DO NOT EDIT.\n")
		fmt.Fprintf(&code, "func (r *%s) Transform(req *http.Request) error {", s.typeName)
	}

	for _, function := range funcs {
		if function.IsZero() {
			continue
		}

		var body strings.Builder
		function.WriteTo(&body, "\t")

		code.WriteString("\n")
		code.WriteString(body.String())
	}

	code.WriteString("\n\treturn nil\n}\n")

	return code.String()
}
