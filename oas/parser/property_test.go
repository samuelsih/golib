package parser

import (
	"go/ast"
	"go/token"
	"go/types"
	"testing"

	"github.com/samuelsih/golib/assert"
)

func TestPropertyRequestFuncs(t *testing.T) {
	tests := []struct {
		name     string
		property Property
		want     string
	}{
		{
			name:     "path string",
			property: NewProperty("Target", types.Typ[types.String], ValueType{kind: KindString}, FieldTag{Type: TagTypePath, Value: "target"}),
			want:     `r.Target = req.PathValue("target")`,
		},
		{
			name:     "query string",
			property: NewProperty("Page", types.Typ[types.String], ValueType{kind: KindString}, FieldTag{Type: TagTypeQuery, Value: "page"}),
			want:     `r.Page = oas.QueryParam(req, "page")`,
		},
		{
			name:     "query int",
			property: NewProperty("Page", types.Typ[types.Int], ValueType{kind: KindInt}, FieldTag{Type: TagTypeQuery, Value: "page"}),
			want:     "page, err := oas.QueryParamInt(req, \"page\")\nif err != nil {\n\treturn err\n}\nr.Page = page",
		},
		{
			name:     "header int32",
			property: NewProperty("Count", types.Typ[types.Int32], ValueType{kind: KindInt32}, FieldTag{Type: TagTypeHeader, Value: "count"}),
			want:     "count, err := oas.GetReqHeaderInt32(req, \"count\")\nif err != nil {\n\treturn err\n}\nr.Count = count",
		},
		{
			name:     "cookie UUID",
			property: NewProperty("Session", types.Typ[types.String], ValueType{kind: KindUUID}, FieldTag{Type: TagTypeCookie, Value: "session"}),
			want:     "session, err := oas.CookieUUID(req, \"session\")\nif err != nil {\n\treturn err\n}\nr.Session = session",
		},
		{
			name:     "form int64",
			property: NewProperty("Limit", types.Typ[types.Int64], ValueType{kind: KindInt64}, FieldTag{Type: TagTypeForm, Value: "limit"}),
			want:     "limit, err := oas.FormValueInt64(req, \"limit\")\nif err != nil {\n\treturn err\n}\nr.Limit = limit",
		},
		{
			name:     "unsupported tag",
			property: NewProperty("Field", types.Typ[types.String], ValueType{kind: KindString}, FieldTag{Type: TagType("json"), Value: "field"}),
			want:     `// oas: unsupported tag "json" for Field`,
		},
		{
			name:     "unsupported type",
			property: NewProperty("Field", nil, ValueType{kind: KindOther}, FieldTag{Type: TagTypeQuery, Value: "field"}),
			want:     "// oas: unsupported type unknown for Field",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.property.RequestFunc().String(), test.want)
		})
	}
}

func TestPropertyRequestFuncParse(t *testing.T) {
	property := NewProperty("Body", nil, ValueType{}, FieldTag{Type: TagTypeParse, Value: "json"})
	want := "if err := oas.DecodeJSON(req, &r.Body); err != nil {\n\treturn err\n}"

	assert.Equal(t, property.RequestFuncParse().String(), want)
	assert.Equal(t, property.RequestFunc().String(), want)

	property.value.pointer = true
	want = "if err := oas.DecodeJSON(req, r.Body); err != nil {\n\treturn err\n}"
	assert.Equal(t, property.RequestFuncParse().String(), want)

	property.tag.Value = "form"
	assert.Equal(t, property.RequestFuncParse().String(), `// oas: unsupported parse tag "form" for Body`)
}

func TestPropertyAssignAndBind(t *testing.T) {
	t.Run("assign pointer", func(t *testing.T) {
		property := NewProperty("Target", types.Typ[types.String], ValueType{kind: KindString, pointer: true}, FieldTag{Type: TagTypePath, Value: "target"})
		want := "target := req.PathValue(\"target\")\nr.Target = &target"

		assert.Equal(t, property.Assign(property.value, `req.PathValue("target")`).String(), want)
	})

	t.Run("assign named", func(t *testing.T) {
		property := NewProperty("Name", nil, ValueType{kind: KindString, named: true, name: "MyString"}, FieldTag{Type: TagTypeQuery, Value: "name"})

		assert.Equal(t, property.Assign(property.value, "value").String(), "r.Name = MyString(value)")
	})

	t.Run("bind pointer named", func(t *testing.T) {
		property := NewProperty("Count", types.Typ[types.Int], ValueType{kind: KindInt, pointer: true, named: true, name: "Count"}, FieldTag{Type: TagTypeQuery, Value: "count"})
		want := "count, err := oas.QueryParamInt(req, \"count\")\nif err != nil {\n\treturn err\n}\ncountValue := Count(count)\nr.Count = &countValue"

		assert.Equal(t, property.Bind(property.value, `oas.QueryParamInt(req, "count")`).String(), want)
	})
}

func TestPropertyAccessors(t *testing.T) {
	typ := types.Typ[types.Int]
	property := NewProperty("UsePagination", typ, ValueType{}, FieldTag{Type: TagTypeQuery, Value: "usePagination"})

	assert.Equal(t, property.Name(), "UsePagination")
	assert.Equal(t, property.Type(), typ)
	assert.Equal(t, property.TagType(), TagTypeQuery)
	assert.Equal(t, property.TagValue(), "usePagination")
	assert.Equal(t, property.TempName(), "usePagination")
	assert.Equal(t, property.TypeName(), "int")
	assert.Equal(t, (Property{}).TypeName(), "unknown")
	assert.Equal(t, NewProperty("Err", nil, ValueType{}, FieldTag{}).TempName(), "errValue")
}

func TestValueType(t *testing.T) {
	tests := []struct {
		kind     ValueKind
		suffix   string
		hasError bool
	}{
		{kind: KindOther},
		{kind: KindString},
		{kind: KindBool, suffix: "Bool", hasError: true},
		{kind: KindInt, suffix: "Int", hasError: true},
		{kind: KindInt32, suffix: "Int32", hasError: true},
		{kind: KindInt64, suffix: "Int64", hasError: true},
		{kind: KindUUID, suffix: "UUID", hasError: true},
	}

	for _, test := range tests {
		value := ValueType{kind: test.kind}
		assert.Equal(t, value.Suffix(), test.suffix)
		assert.Equal(t, value.HasError(), test.hasError)
	}

	assert.Equal(t, (ValueType{}).Convert("value"), "value")
	assert.Equal(t, (ValueType{named: true, name: "ID"}).Convert("value"), "ID(value)")
}

func TestMakeValueType(t *testing.T) {
	localPkg := types.NewPackage("example.com/sample", "sample")
	idType := types.NewNamed(types.NewTypeName(token.NoPos, localPkg, "ID", nil), types.Typ[types.String], nil)

	uuidPkg := types.NewPackage("uuid", "uuid")
	uuidType := types.NewNamed(types.NewTypeName(token.NoPos, uuidPkg, "UUID", nil), types.NewStruct(nil, nil), nil)

	tests := []struct {
		name string
		typ  types.Type
		expr ast.Expr
		pkg  *types.Package
		want ValueType
	}{
		{
			name: "string",
			typ:  types.Typ[types.String],
			want: ValueType{kind: KindString},
		},
		{
			name: "pointer int",
			typ:  types.NewPointer(types.Typ[types.Int]),
			want: ValueType{kind: KindInt, pointer: true},
		},
		{
			name: "named string",
			typ:  idType,
			pkg:  localPkg,
			want: ValueType{kind: KindString, named: true, name: "ID"},
		},
		{
			name: "UUID",
			typ:  uuidType,
			want: ValueType{kind: KindUUID},
		},
		{
			name: "fallback expression",
			expr: ast.NewIdent("int"),
			want: ValueType{kind: KindInt},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, MakeValueType(test.typ, test.expr, test.pkg), test.want)
		})
	}

	assert.True(t, IsUUID(uuidType))
	assert.False(t, IsUUID(idType))
	assert.Equal(t, Qualifier(localPkg)(localPkg), "")
	assert.Equal(t, Qualifier(localPkg)(uuidPkg), "uuid")
	assert.Equal(t, Qualifier(localPkg)(nil), "")
}

func TestValueKindFrom(t *testing.T) {
	basicTests := []struct {
		basic types.BasicKind
		want  ValueKind
	}{
		{basic: types.String, want: KindString},
		{basic: types.Bool, want: KindBool},
		{basic: types.Int, want: KindInt},
		{basic: types.Int32, want: KindInt32},
		{basic: types.Int64, want: KindInt64},
		{basic: types.Float64, want: KindOther},
	}

	for _, test := range basicTests {
		assert.Equal(t, KindFromBasic(test.basic), test.want)
	}

	exprTests := []struct {
		expr ast.Expr
		want ValueKind
	}{
		{expr: ast.NewIdent("string"), want: KindString},
		{expr: ast.NewIdent("bool"), want: KindBool},
		{expr: ast.NewIdent("int"), want: KindInt},
		{expr: ast.NewIdent("int32"), want: KindInt32},
		{expr: ast.NewIdent("int64"), want: KindInt64},
		{expr: ast.NewIdent("UUID"), want: KindUUID},
		{expr: &ast.SelectorExpr{X: ast.NewIdent("uuid"), Sel: ast.NewIdent("UUID")}, want: KindUUID},
		{expr: &ast.StarExpr{X: ast.NewIdent("int")}, want: KindInt},
		{expr: ast.NewIdent("float64"), want: KindOther},
	}

	for _, test := range exprTests {
		assert.Equal(t, KindFromExpr(test.expr), test.want)
	}
}
