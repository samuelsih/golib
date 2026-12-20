package parser

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"

	"github.com/samuelsih/golib/stringx"
)

// Property is one relevant field of an annotated request or response struct.
type Property struct {
	FieldName string
	ParamName string
	GoType    types.Type

	tag   FieldTag
	value ValueType
}

func (p Property) Name() string {
	return p.FieldName
}

func (p Property) Type() types.Type {
	return p.GoType
}

func (p Property) TagType() TagType {
	return p.tag.Type
}

func (p Property) TagValue() string {
	return p.tag.Value
}

func (p Property) RequestFunc() RequestFunc {
	return p.RequestFuncFor(p.tag.Type)
}

func (p Property) RequestFuncPath() RequestFunc {
	return p.RequestFuncFor(TagTypePath)
}

func (p Property) RequestFuncQuery() RequestFunc {
	return p.RequestFuncFor(TagTypeQuery)
}

func (p Property) RequestFuncHeader() RequestFunc {
	return p.RequestFuncFor(TagTypeHeader)
}

func (p Property) RequestFuncCookie() RequestFunc {
	return p.RequestFuncFor(TagTypeCookie)
}

func (p Property) RequestFuncForm() RequestFunc {
	return p.RequestFuncFor(TagTypeForm)
}

// RequestFuncParse returns the binding operation for a parsed body property.
func (p Property) RequestFuncParse() RequestFunc {
	switch strings.ToLower(p.tag.Value) {
	case "json":
		target := "&r." + p.FieldName
		if p.value.pointer {
			target = "r." + p.FieldName
		}

		return NewRequestFunc(
			fmt.Sprintf("if err := websrv.DecodeJSON(req, %s); err != nil {", target),
			"\treturn err",
			"}",
		)
	default:
		return RequestCommentFunc("websrv: unsupported parse tag %q for %s", p.tag.Value, p.FieldName)
	}
}

// RequestFuncFor returns the binding operation for tag.
func (p Property) RequestFuncFor(tag TagType) RequestFunc {
	if tag == TagTypeParse {
		return p.RequestFuncParse()
	}

	if tag == TagTypePath {
		if p.value.nullType != "" {
			return RequestCommentFunc("websrv: %s is not supported for path %s", p.TypeName(), p.FieldName)
		}

		if p.value.kind == KindTime {
			format, ok := p.tag.TimeLayout()
			if !ok {
				return RequestCommentFunc("websrv: %s requires timeFormat or timeFormatRaw", p.FieldName)
			}

			return p.RequestBind(p.value, fmt.Sprintf("httpx.PathValueTime(req, %q, %s)", p.ParamName, format))
		}

		switch p.value.kind {
		case KindInt8, KindInt16, KindUint, KindUint8, KindUint16, KindFloat32, KindFloat64, KindUint32, KindUint64:
			return p.RequestBind(p.value, fmt.Sprintf("httpx.PathValue%s(req, %q)", p.value.RequestSuffix(), p.ParamName))
		}

		return p.RequestBind(p.value, fmt.Sprintf("req.PathValue(%q)", p.ParamName))
	}

	base, ok := tag.RequestReader()
	if !ok {
		return RequestCommentFunc("websrv: unsupported tag %q for %s", tag, p.FieldName)
	}

	if p.value.kind == KindOther {
		return RequestCommentFunc("websrv: unsupported type %s for %s", p.TypeName(), p.FieldName)
	}

	if p.value.kind == KindTime {
		format, ok := p.tag.TimeLayout()
		if !ok {
			return RequestCommentFunc("websrv: %s requires timeFormat or timeFormatRaw", p.FieldName)
		}

		return p.RequestBind(p.value, fmt.Sprintf("%s%s(req, %q, %s)", base, p.value.RequestHelperSuffix(), p.ParamName, format))
	}

	call := fmt.Sprintf("%s%s(req, %q)", base, p.value.RequestHelperSuffix(), p.ParamName)

	return p.RequestBind(p.value, call)
}

// RequestBind assigns the value of expr to the property and handles parse
// errors while binding a request.
func (p Property) RequestBind(value ValueType, expr string) RequestFunc {
	if !value.RequestHasError() {
		return p.RequestAssign(value, expr)
	}

	temp := p.RequestTempName()
	lines := []string{
		fmt.Sprintf("%s, err := %s", temp, expr),
		"if err != nil {",
		"\treturn err",
		"}",
	}

	switch {
	case value.pointer && value.named:
		converted := temp + "Value"
		lines = append(lines,
			fmt.Sprintf("%s := %s", converted, value.RequestConvert(temp)),
			fmt.Sprintf("r.%s = &%s", p.FieldName, converted),
		)
	case value.pointer:
		lines = append(lines, fmt.Sprintf("r.%s = &%s", p.FieldName, temp))
	default:
		lines = append(lines, fmt.Sprintf("r.%s = %s", p.FieldName, value.RequestConvert(temp)))
	}

	return NewRequestFunc(lines...)
}

// RequestAssign assigns expr to the property while binding a request.
func (p Property) RequestAssign(value ValueType, expr string) RequestFunc {
	if value.pointer {
		temp := p.RequestTempName()

		return NewRequestFunc(
			fmt.Sprintf("%s := %s", temp, value.RequestConvert(expr)),
			fmt.Sprintf("r.%s = &%s", p.FieldName, temp),
		)
	}

	return NewRequestFunc(fmt.Sprintf("r.%s = %s", p.FieldName, value.RequestConvert(expr)))
}

// RequestTempName returns the local variable name used while binding a
// request.
func (p Property) RequestTempName() string {
	name := stringx.CamelCase(p.FieldName)
	if name == "err" || name == "req" || name == "r" {
		return name + "Value"
	}

	return name
}

// TypeName returns the Go type name of the property.
func (p Property) TypeName() string {
	if p.value.nullType != "" {
		if p.value.pointer {
			return "*" + p.value.nullType
		}

		return p.value.nullType
	}

	if p.GoType == nil {
		return "unknown"
	}

	return types.TypeString(p.GoType, nil)
}

// ValueKind is the bindable kind of a Go value.
type ValueKind uint8

const (
	KindOther ValueKind = iota
	KindString
	KindBool
	KindInt
	KindInt8
	KindInt16
	KindInt32
	KindInt64
	KindUint
	KindUint8
	KindUint16
	KindUint32
	KindUint64
	KindFloat32
	KindFloat64
	KindUUID
	KindTime
)

// ValueType describes how a Go value is read and assigned.
type ValueType struct {
	kind     ValueKind
	pointer  bool
	named    bool
	name     string
	nullType string
}

// RequestSuffix returns the websrv request helper suffix for the value kind.
func (v ValueType) RequestSuffix() string {
	switch v.kind {
	case KindBool:
		return "Bool"
	case KindInt:
		return "Int"
	case KindInt8:
		return "Int8"
	case KindInt16:
		return "Int16"
	case KindInt32:
		return "Int32"
	case KindInt64:
		return "Int64"
	case KindUint:
		return "Uint"
	case KindUint8:
		return "Uint8"
	case KindUint16:
		return "Uint16"
	case KindUint32:
		return "Uint32"
	case KindUint64:
		return "Uint64"
	case KindFloat32:
		return "Float32"
	case KindFloat64:
		return "Float64"
	case KindUUID:
		return "UUID"
	case KindTime:
		return "Time"
	default:
		return ""
	}
}

// RequestHasError reports whether reading the value can fail while binding a
// request.
func (v ValueType) RequestHasError() bool {
	return v.nullType != "" || (v.kind != KindString && v.kind != KindOther)
}

// RequestHelperSuffix returns the websrv request helper suffix for the value,
// including the Null prefix for null values.
func (v ValueType) RequestHelperSuffix() string {
	if v.nullType == "" {
		return v.RequestSuffix()
	}

	if v.kind == KindString {
		return "NullString"
	}

	return "Null" + v.RequestSuffix()
}

// RequestConvert wraps expr in the named type of the value, when needed while
// binding a request.
func (v ValueType) RequestConvert(expr string) string {
	if v.named && v.name != "" {
		return v.name + "(" + expr + ")"
	}

	return expr
}

// MakeValueType describes the bindable type of typ.
func MakeValueType(typ types.Type, expr ast.Expr, pkg *types.Package) ValueType {
	if value, ok := nullValueTypeFromExpr(expr); ok {
		return value
	}

	var value ValueType

	for typ != nil {
		typ = types.Unalias(typ)

		pointer, ok := typ.(*types.Pointer)
		if !ok {
			break
		}

		value.pointer = true
		typ = pointer.Elem()
	}

	switch t := typ.(type) {
	case *types.Basic:
		value.kind = KindFromBasic(t.Kind())
	case *types.Named:
		if IsTime(t) {
			value.kind = KindTime
			break
		}

		if IsUUID(t) {
			value.kind = KindUUID
			break
		}

		if basic, ok := t.Underlying().(*types.Basic); ok {
			value.kind = KindFromBasic(basic.Kind())
			if value.kind != KindOther {
				value.named = true
				value.name = types.TypeString(t, Qualifier(pkg))
			}
		}
	}

	if value.kind == KindOther {
		value.kind = KindFromExpr(expr)
	}

	return value
}

// KindFromBasic maps a Go basic kind to a value kind.
func KindFromBasic(kind types.BasicKind) ValueKind {
	switch kind {
	case types.String:
		return KindString
	case types.Bool:
		return KindBool
	case types.Int:
		return KindInt
	case types.Int8:
		return KindInt8
	case types.Int16:
		return KindInt16
	case types.Int32:
		return KindInt32
	case types.Int64:
		return KindInt64
	case types.Uint:
		return KindUint
	case types.Uint8:
		return KindUint8
	case types.Uint16:
		return KindUint16
	case types.Uint32:
		return KindUint32
	case types.Uint64:
		return KindUint64
	case types.Float32:
		return KindFloat32
	case types.Float64:
		return KindFloat64
	default:
		return KindOther
	}
}

// KindFromExpr maps a Go type expression to a value kind.
func KindFromExpr(expr ast.Expr) ValueKind {
	switch e := expr.(type) {
	case *ast.StarExpr:
		return KindFromExpr(e.X)
	case *ast.SelectorExpr:
		if e.Sel.Name == "UUID" {
			return KindUUID
		}

		if e.Sel.Name == "Time" {
			if ident, ok := e.X.(*ast.Ident); ok && ident.Name == "time" {
				return KindTime
			}
		}
	case *ast.Ident:
		switch e.Name {
		case "string":
			return KindString
		case "bool":
			return KindBool
		case "int":
			return KindInt
		case "int8":
			return KindInt8
		case "int16":
			return KindInt16
		case "int32":
			return KindInt32
		case "int64":
			return KindInt64
		case "uint":
			return KindUint
		case "uint8":
			return KindUint8
		case "uint16":
			return KindUint16
		case "uint32":
			return KindUint32
		case "uint64":
			return KindUint64
		case "float32":
			return KindFloat32
		case "float64":
			return KindFloat64
		case "UUID":
			return KindUUID
		}
	}

	return KindOther
}

func nullValueTypeFromExpr(expr ast.Expr) (ValueType, bool) {
	pointer := false

	for {
		star, ok := expr.(*ast.StarExpr)
		if !ok {
			break
		}

		pointer = true
		expr = star.X
	}

	switch e := expr.(type) {
	case *ast.SelectorExpr:
		ident, ok := e.X.(*ast.Ident)
		if !ok || ident.Name != "null" {
			return ValueType{}, false
		}

		value := ValueType{pointer: pointer, nullType: types.ExprString(expr)}

		if kind, ok := nullKindFromName(e.Sel.Name); ok {
			value.kind = kind
		}

		return value, true
	case *ast.IndexExpr:
		sel, ok := e.X.(*ast.SelectorExpr)
		if !ok {
			return ValueType{}, false
		}

		ident, ok := sel.X.(*ast.Ident)
		if !ok || ident.Name != "null" || sel.Sel.Name != "Value" {
			return ValueType{}, false
		}

		value := ValueType{pointer: pointer, nullType: types.ExprString(expr)}

		if kind := KindFromExpr(e.Index); nullValueKindSupported(kind) {
			value.kind = kind
		}

		return value, true
	default:
		return ValueType{}, false
	}
}

func nullKindFromName(name string) (ValueKind, bool) {
	switch name {
	case "String":
		return KindString, true
	case "Bool":
		return KindBool, true
	case "Int":
		return KindInt, true
	case "Int16":
		return KindInt16, true
	case "Int32":
		return KindInt32, true
	case "Int64":
		return KindInt64, true
	case "Float":
		return KindFloat64, true
	case "Time":
		return KindTime, true
	default:
		return KindOther, false
	}
}

// nullValueKindSupported reports whether the httpx Null helper for kind
// returns null.Value[kind] instead of a dedicated null type.
func nullValueKindSupported(kind ValueKind) bool {
	switch kind {
	case KindInt8, KindUint, KindUint8, KindUint16, KindFloat32, KindUint32, KindUint64, KindUUID:
		return true
	default:
		return false
	}
}

// IsUUID reports whether t is the UUID type.
func IsUUID(t *types.Named) bool {
	obj := t.Obj()
	if obj == nil || obj.Name() != "UUID" || obj.Pkg() == nil {
		return false
	}

	return obj.Pkg().Path() == "uuid"
}

// IsTime reports whether t is the time.Time type.
func IsTime(t *types.Named) bool {
	obj := t.Obj()
	if obj == nil || obj.Name() != "Time" || obj.Pkg() == nil {
		return false
	}

	return obj.Pkg().Path() == "time"
}

// Qualifier prints local types without a package prefix.
func Qualifier(current *types.Package) types.Qualifier {
	return func(other *types.Package) string {
		if other == nil || other == current {
			return ""
		}

		return other.Name()
	}
}
