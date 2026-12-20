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
			want:     `r.Page = httpx.QueryParam(req, "page")`,
		},
		{
			name:     "query int",
			property: NewProperty("Page", types.Typ[types.Int], ValueType{kind: KindInt}, FieldTag{Type: TagTypeQuery, Value: "page"}),
			want:     "page, err := httpx.QueryParamInt(req, \"page\")\nif err != nil {\n\treturn err\n}\nr.Page = page",
		},
		{
			name:     "header int8",
			property: NewProperty("Count", types.Typ[types.Int8], ValueType{kind: KindInt8}, FieldTag{Type: TagTypeHeader, Value: "count"}),
			want:     "count, err := httpx.GetReqHeaderInt8(req, \"count\")\nif err != nil {\n\treturn err\n}\nr.Count = count",
		},
		{
			name:     "header int16",
			property: NewProperty("Count", types.Typ[types.Int16], ValueType{kind: KindInt16}, FieldTag{Type: TagTypeHeader, Value: "count"}),
			want:     "count, err := httpx.GetReqHeaderInt16(req, \"count\")\nif err != nil {\n\treturn err\n}\nr.Count = count",
		},
		{
			name:     "cookie uint8",
			property: NewProperty("Size", types.Typ[types.Uint8], ValueType{kind: KindUint8}, FieldTag{Type: TagTypeCookie, Value: "size"}),
			want:     "size, err := httpx.CookieUint8(req, \"size\")\nif err != nil {\n\treturn err\n}\nr.Size = size",
		},
		{
			name:     "header int32",
			property: NewProperty("Count", types.Typ[types.Int32], ValueType{kind: KindInt32}, FieldTag{Type: TagTypeHeader, Value: "count"}),
			want:     "count, err := httpx.GetReqHeaderInt32(req, \"count\")\nif err != nil {\n\treturn err\n}\nr.Count = count",
		},
		{
			name:     "cookie UUID",
			property: NewProperty("Session", types.Typ[types.String], ValueType{kind: KindUUID}, FieldTag{Type: TagTypeCookie, Value: "session"}),
			want:     "session, err := httpx.CookieUUID(req, \"session\")\nif err != nil {\n\treturn err\n}\nr.Session = session",
		},
		{
			name:     "form int64",
			property: NewProperty("Limit", types.Typ[types.Int64], ValueType{kind: KindInt64}, FieldTag{Type: TagTypeForm, Value: "limit"}),
			want:     "limit, err := httpx.FormValueInt64(req, \"limit\")\nif err != nil {\n\treturn err\n}\nr.Limit = limit",
		},
		{
			name:     "path int8",
			property: NewProperty("Value", types.Typ[types.Int8], ValueType{kind: KindInt8}, FieldTag{Type: TagTypePath, Value: "value"}),
			want:     "value, err := httpx.PathValueInt8(req, \"value\")\nif err != nil {\n\treturn err\n}\nr.Value = value",
		},
		{
			name:     "path int16",
			property: NewProperty("Value", types.Typ[types.Int16], ValueType{kind: KindInt16}, FieldTag{Type: TagTypePath, Value: "value"}),
			want:     "value, err := httpx.PathValueInt16(req, \"value\")\nif err != nil {\n\treturn err\n}\nr.Value = value",
		},
		{
			name:     "path uint",
			property: NewProperty("Value", types.Typ[types.Uint], ValueType{kind: KindUint}, FieldTag{Type: TagTypePath, Value: "value"}),
			want:     "value, err := httpx.PathValueUint(req, \"value\")\nif err != nil {\n\treturn err\n}\nr.Value = value",
		},
		{
			name:     "path uint8",
			property: NewProperty("Value", types.Typ[types.Uint8], ValueType{kind: KindUint8}, FieldTag{Type: TagTypePath, Value: "value"}),
			want:     "value, err := httpx.PathValueUint8(req, \"value\")\nif err != nil {\n\treturn err\n}\nr.Value = value",
		},
		{
			name:     "path uint16",
			property: NewProperty("Value", types.Typ[types.Uint16], ValueType{kind: KindUint16}, FieldTag{Type: TagTypePath, Value: "value"}),
			want:     "value, err := httpx.PathValueUint16(req, \"value\")\nif err != nil {\n\treturn err\n}\nr.Value = value",
		},
		{
			name:     "path float32",
			property: NewProperty("Value", types.Typ[types.Float32], ValueType{kind: KindFloat32}, FieldTag{Type: TagTypePath, Value: "value"}),
			want:     "value, err := httpx.PathValueFloat32(req, \"value\")\nif err != nil {\n\treturn err\n}\nr.Value = value",
		},
		{
			name:     "path float64",
			property: NewProperty("Value", types.Typ[types.Float64], ValueType{kind: KindFloat64}, FieldTag{Type: TagTypePath, Value: "value"}),
			want:     "value, err := httpx.PathValueFloat64(req, \"value\")\nif err != nil {\n\treturn err\n}\nr.Value = value",
		},
		{
			name:     "path uint32",
			property: NewProperty("Value", types.Typ[types.Uint32], ValueType{kind: KindUint32}, FieldTag{Type: TagTypePath, Value: "value"}),
			want:     "value, err := httpx.PathValueUint32(req, \"value\")\nif err != nil {\n\treturn err\n}\nr.Value = value",
		},
		{
			name:     "path uint64",
			property: NewProperty("Value", types.Typ[types.Uint64], ValueType{kind: KindUint64}, FieldTag{Type: TagTypePath, Value: "value"}),
			want:     "value, err := httpx.PathValueUint64(req, \"value\")\nif err != nil {\n\treturn err\n}\nr.Value = value",
		},
		{
			name:     "query uint",
			property: NewProperty("Count", types.Typ[types.Uint], ValueType{kind: KindUint}, FieldTag{Type: TagTypeQuery, Value: "count"}),
			want:     "count, err := httpx.QueryParamUint(req, \"count\")\nif err != nil {\n\treturn err\n}\nr.Count = count",
		},
		{
			name:     "query uint32",
			property: NewProperty("Count", types.Typ[types.Uint32], ValueType{kind: KindUint32}, FieldTag{Type: TagTypeQuery, Value: "count"}),
			want:     "count, err := httpx.QueryParamUint32(req, \"count\")\nif err != nil {\n\treturn err\n}\nr.Count = count",
		},
		{
			name:     "query uint16",
			property: NewProperty("Count", types.Typ[types.Uint16], ValueType{kind: KindUint16}, FieldTag{Type: TagTypeQuery, Value: "count"}),
			want:     "count, err := httpx.QueryParamUint16(req, \"count\")\nif err != nil {\n\treturn err\n}\nr.Count = count",
		},
		{
			name:     "header float64",
			property: NewProperty("Ratio", types.Typ[types.Float64], ValueType{kind: KindFloat64}, FieldTag{Type: TagTypeHeader, Value: "ratio"}),
			want:     "ratio, err := httpx.GetReqHeaderFloat64(req, \"ratio\")\nif err != nil {\n\treturn err\n}\nr.Ratio = ratio",
		},
		{
			name:     "cookie float32",
			property: NewProperty("Ratio", types.Typ[types.Float32], ValueType{kind: KindFloat32}, FieldTag{Type: TagTypeCookie, Value: "ratio"}),
			want:     "ratio, err := httpx.CookieFloat32(req, \"ratio\")\nif err != nil {\n\treturn err\n}\nr.Ratio = ratio",
		},
		{
			name:     "form uint64",
			property: NewProperty("Count", types.Typ[types.Uint64], ValueType{kind: KindUint64}, FieldTag{Type: TagTypeForm, Value: "count"}),
			want:     "count, err := httpx.FormValueUint64(req, \"count\")\nif err != nil {\n\treturn err\n}\nr.Count = count",
		},
		{
			name:     "path time",
			property: NewProperty("StartAt", nil, ValueType{kind: KindTime}, FieldTag{Type: TagTypePath, Value: "start_at", TimeFormat: "time.RFC3339"}),
			want:     "startAt, err := httpx.PathValueTime(req, \"start_at\", time.RFC3339)\nif err != nil {\n\treturn err\n}\nr.StartAt = startAt",
		},
		{
			name:     "query time",
			property: NewProperty("StartAt", nil, ValueType{kind: KindTime}, FieldTag{Type: TagTypeQuery, Value: "start_at", TimeFormat: "time.RFC3339"}),
			want:     "startAt, err := httpx.QueryParamTime(req, \"start_at\", time.RFC3339)\nif err != nil {\n\treturn err\n}\nr.StartAt = startAt",
		},
		{
			name:     "header time raw",
			property: NewProperty("StartAt", nil, ValueType{kind: KindTime}, FieldTag{Type: TagTypeHeader, Value: "start_at", TimeFormatRaw: "2006-01-02"}),
			want:     "startAt, err := httpx.GetReqHeaderTime(req, \"start_at\", \"2006-01-02\")\nif err != nil {\n\treturn err\n}\nr.StartAt = startAt",
		},
		{
			name:     "cookie time raw",
			property: NewProperty("StartAt", nil, ValueType{kind: KindTime}, FieldTag{Type: TagTypeCookie, Value: "start_at", TimeFormatRaw: "2006-01-02"}),
			want:     "startAt, err := httpx.CookieTime(req, \"start_at\", \"2006-01-02\")\nif err != nil {\n\treturn err\n}\nr.StartAt = startAt",
		},
		{
			name:     "form time",
			property: NewProperty("StartAt", nil, ValueType{kind: KindTime}, FieldTag{Type: TagTypeForm, Value: "start_at", TimeFormat: "time.RFC3339"}),
			want:     "startAt, err := httpx.FormValueTime(req, \"start_at\", time.RFC3339)\nif err != nil {\n\treturn err\n}\nr.StartAt = startAt",
		},
		{
			name:     "pointer time",
			property: NewProperty("StartAt", nil, ValueType{kind: KindTime, pointer: true}, FieldTag{Type: TagTypeQuery, Value: "start_at", TimeFormat: "time.RFC3339"}),
			want:     "startAt, err := httpx.QueryParamTime(req, \"start_at\", time.RFC3339)\nif err != nil {\n\treturn err\n}\nr.StartAt = &startAt",
		},
		{
			name:     "time missing format",
			property: NewProperty("StartAt", nil, ValueType{kind: KindTime}, FieldTag{Type: TagTypeQuery, Value: "start_at"}),
			want:     "// websrv: StartAt requires timeFormat or timeFormatRaw",
		},
		{
			name:     "time both formats",
			property: NewProperty("StartAt", nil, ValueType{kind: KindTime}, FieldTag{Type: TagTypeQuery, Value: "start_at", TimeFormat: "time.RFC3339", TimeFormatRaw: "2006-01-02"}),
			want:     "startAt, err := httpx.QueryParamTime(req, \"start_at\", time.RFC3339)\nif err != nil {\n\treturn err\n}\nr.StartAt = startAt",
		},
		{
			name:     "unsupported tag",
			property: NewProperty("Field", types.Typ[types.String], ValueType{kind: KindString}, FieldTag{Type: TagType("json"), Value: "field"}),
			want:     `// websrv: unsupported tag "json" for Field`,
		},
		{
			name:     "unsupported type",
			property: NewProperty("Field", nil, ValueType{kind: KindOther}, FieldTag{Type: TagTypeQuery, Value: "field"}),
			want:     "// websrv: unsupported type unknown for Field",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.property.RequestFunc().String(), test.want)
		})
	}
}

func TestPropertyRequestFuncsNull(t *testing.T) {
	tests := []struct {
		name     string
		property Property
		want     string
	}{
		{
			name:     "query null string",
			property: NewProperty("Name", nil, ValueType{kind: KindString, nullType: "null.String"}, FieldTag{Type: TagTypeQuery, Value: "name"}),
			want:     "name, err := httpx.QueryParamNullString(req, \"name\")\nif err != nil {\n\treturn err\n}\nr.Name = name",
		},
		{
			name:     "query null int",
			property: NewProperty("Page", nil, ValueType{kind: KindInt, nullType: "null.Int"}, FieldTag{Type: TagTypeQuery, Value: "page"}),
			want:     "page, err := httpx.QueryParamNullInt(req, \"page\")\nif err != nil {\n\treturn err\n}\nr.Page = page",
		},
		{
			name:     "header null bool",
			property: NewProperty("Flag", nil, ValueType{kind: KindBool, nullType: "null.Bool"}, FieldTag{Type: TagTypeHeader, Value: "x-flag"}),
			want:     "flag, err := httpx.GetReqHeaderNullBool(req, \"x-flag\")\nif err != nil {\n\treturn err\n}\nr.Flag = flag",
		},
		{
			name:     "cookie null UUID",
			property: NewProperty("Token", nil, ValueType{kind: KindUUID, nullType: "null.Value[uuid.UUID]"}, FieldTag{Type: TagTypeCookie, Value: "token"}),
			want:     "token, err := httpx.CookieNullUUID(req, \"token\")\nif err != nil {\n\treturn err\n}\nr.Token = token",
		},
		{
			name:     "form null time",
			property: NewProperty("StartAt", nil, ValueType{kind: KindTime, nullType: "null.Time"}, FieldTag{Type: TagTypeForm, Value: "start_at", TimeFormat: "time.RFC3339"}),
			want:     "startAt, err := httpx.FormValueNullTime(req, \"start_at\", time.RFC3339)\nif err != nil {\n\treturn err\n}\nr.StartAt = startAt",
		},
		{
			name:     "query null uint16",
			property: NewProperty("Count", nil, ValueType{kind: KindUint16, nullType: "null.Value[uint16]"}, FieldTag{Type: TagTypeQuery, Value: "count"}),
			want:     "count, err := httpx.QueryParamNullUint16(req, \"count\")\nif err != nil {\n\treturn err\n}\nr.Count = count",
		},
		{
			name:     "path null int",
			property: NewProperty("ID", nil, ValueType{kind: KindInt, nullType: "null.Int"}, FieldTag{Type: TagTypePath, Value: "id"}),
			want:     "// websrv: null.Int is not supported for path ID",
		},
		{
			name:     "unsupported null value",
			property: NewProperty("Field", nil, ValueType{kind: KindOther, nullType: "null.Value[int16]"}, FieldTag{Type: TagTypeQuery, Value: "field"}),
			want:     "// websrv: unsupported type null.Value[int16] for Field",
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
	want := "if err := websrv.DecodeJSON(req, &r.Body); err != nil {\n\treturn err\n}"

	assert.Equal(t, property.RequestFuncParse().String(), want)
	assert.Equal(t, property.RequestFunc().String(), want)

	property.value.pointer = true
	want = "if err := websrv.DecodeJSON(req, r.Body); err != nil {\n\treturn err\n}"
	assert.Equal(t, property.RequestFuncParse().String(), want)

	property.tag.Value = "form"
	assert.Equal(t, property.RequestFuncParse().String(), `// websrv: unsupported parse tag "form" for Body`)
}

func TestPropertyRequestAssignAndBind(t *testing.T) {
	t.Run("assign pointer", func(t *testing.T) {
		property := NewProperty("Target", types.Typ[types.String], ValueType{kind: KindString, pointer: true}, FieldTag{Type: TagTypePath, Value: "target"})
		want := "target := req.PathValue(\"target\")\nr.Target = &target"

		assert.Equal(t, property.RequestAssign(property.value, `req.PathValue("target")`).String(), want)
	})

	t.Run("assign named", func(t *testing.T) {
		property := NewProperty("Name", nil, ValueType{kind: KindString, named: true, name: "MyString"}, FieldTag{Type: TagTypeQuery, Value: "name"})

		assert.Equal(t, property.RequestAssign(property.value, "value").String(), "r.Name = MyString(value)")
	})

	t.Run("bind pointer named", func(t *testing.T) {
		property := NewProperty("Count", types.Typ[types.Int], ValueType{kind: KindInt, pointer: true, named: true, name: "Count"}, FieldTag{Type: TagTypeQuery, Value: "count"})
		want := "count, err := httpx.QueryParamInt(req, \"count\")\nif err != nil {\n\treturn err\n}\ncountValue := Count(count)\nr.Count = &countValue"

		assert.Equal(t, property.RequestBind(property.value, `httpx.QueryParamInt(req, "count")`).String(), want)
	})
}

func TestPropertyRequestAccessors(t *testing.T) {
	typ := types.Typ[types.Int]
	property := NewProperty("UsePagination", typ, ValueType{}, FieldTag{Type: TagTypeQuery, Value: "usePagination"})

	assert.Equal(t, property.Name(), "UsePagination")
	assert.Equal(t, property.Type(), typ)
	assert.Equal(t, property.TagType(), TagTypeQuery)
	assert.Equal(t, property.TagValue(), "usePagination")
	assert.Equal(t, property.RequestTempName(), "usePagination")
	assert.Equal(t, property.TypeName(), "int")
	assert.Equal(t, (Property{}).TypeName(), "unknown")
	assert.Equal(t, NewProperty("Err", nil, ValueType{}, FieldTag{}).RequestTempName(), "errValue")
}

func TestValueTypeRequestHelpers(t *testing.T) {
	tests := []struct {
		kind     ValueKind
		suffix   string
		hasError bool
	}{
		{kind: KindOther},
		{kind: KindString},
		{kind: KindBool, suffix: "Bool", hasError: true},
		{kind: KindInt, suffix: "Int", hasError: true},
		{kind: KindInt8, suffix: "Int8", hasError: true},
		{kind: KindInt16, suffix: "Int16", hasError: true},
		{kind: KindInt32, suffix: "Int32", hasError: true},
		{kind: KindInt64, suffix: "Int64", hasError: true},
		{kind: KindUint, suffix: "Uint", hasError: true},
		{kind: KindUint8, suffix: "Uint8", hasError: true},
		{kind: KindUint16, suffix: "Uint16", hasError: true},
		{kind: KindUint32, suffix: "Uint32", hasError: true},
		{kind: KindUint64, suffix: "Uint64", hasError: true},
		{kind: KindFloat32, suffix: "Float32", hasError: true},
		{kind: KindFloat64, suffix: "Float64", hasError: true},
		{kind: KindUUID, suffix: "UUID", hasError: true},
		{kind: KindTime, suffix: "Time", hasError: true},
	}

	for _, test := range tests {
		value := ValueType{kind: test.kind}
		assert.Equal(t, value.RequestSuffix(), test.suffix)
		assert.Equal(t, value.RequestHasError(), test.hasError)
	}

	assert.Equal(t, (ValueType{}).RequestConvert("value"), "value")
	assert.Equal(t, (ValueType{named: true, name: "ID"}).RequestConvert("value"), "ID(value)")
	assert.Equal(t, (ValueType{kind: KindString}).RequestHelperSuffix(), "")
	assert.Equal(t, (ValueType{kind: KindString, nullType: "null.String"}).RequestHelperSuffix(), "NullString")
	assert.Equal(t, (ValueType{kind: KindInt, nullType: "null.Int"}).RequestHelperSuffix(), "NullInt")
	assert.Equal(t, (ValueType{kind: KindUint16, nullType: "null.Value[uint16]"}).RequestHelperSuffix(), "NullUint16")
	assert.True(t, (ValueType{kind: KindString, nullType: "null.String"}).RequestHasError())
}

func TestMakeValueType(t *testing.T) {
	localPkg := types.NewPackage("example.com/sample", "sample")
	idType := types.NewNamed(types.NewTypeName(token.NoPos, localPkg, "ID", nil), types.Typ[types.String], nil)

	uuidPkg := types.NewPackage("uuid", "uuid")
	uuidType := types.NewNamed(types.NewTypeName(token.NoPos, uuidPkg, "UUID", nil), types.NewStruct(nil, nil), nil)

	timePkg := types.NewPackage("time", "time")
	timeType := types.NewNamed(types.NewTypeName(token.NoPos, timePkg, "Time", nil), types.NewStruct(nil, nil), nil)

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
			name: "int8",
			typ:  types.Typ[types.Int8],
			want: ValueType{kind: KindInt8},
		},
		{
			name: "int16",
			typ:  types.Typ[types.Int16],
			want: ValueType{kind: KindInt16},
		},
		{
			name: "uint",
			typ:  types.Typ[types.Uint],
			want: ValueType{kind: KindUint},
		},
		{
			name: "uint8",
			typ:  types.Typ[types.Uint8],
			want: ValueType{kind: KindUint8},
		},
		{
			name: "uint32",
			typ:  types.Typ[types.Uint32],
			want: ValueType{kind: KindUint32},
		},
		{
			name: "uint64",
			typ:  types.Typ[types.Uint64],
			want: ValueType{kind: KindUint64},
		},
		{
			name: "float32",
			typ:  types.Typ[types.Float32],
			want: ValueType{kind: KindFloat32},
		},
		{
			name: "float64",
			typ:  types.Typ[types.Float64],
			want: ValueType{kind: KindFloat64},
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
			name: "time.Time",
			typ:  timeType,
			want: ValueType{kind: KindTime},
		},
		{
			name: "null string",
			expr: nullSelector("String"),
			want: ValueType{kind: KindString, nullType: "null.String"},
		},
		{
			name: "null int pointer",
			expr: &ast.StarExpr{X: nullSelector("Int")},
			want: ValueType{kind: KindInt, pointer: true, nullType: "null.Int"},
		},
		{
			name: "null value int8",
			expr: &ast.IndexExpr{X: nullSelector("Value"), Index: ast.NewIdent("int8")},
			want: ValueType{kind: KindInt8, nullType: "null.Value[int8]"},
		},
		{
			name: "null value uuid",
			expr: &ast.IndexExpr{X: nullSelector("Value"), Index: &ast.SelectorExpr{X: ast.NewIdent("uuid"), Sel: ast.NewIdent("UUID")}},
			want: ValueType{kind: KindUUID, nullType: "null.Value[uuid.UUID]"},
		},
		{
			name: "null value unsupported",
			expr: &ast.IndexExpr{X: nullSelector("Value"), Index: ast.NewIdent("int16")},
			want: ValueType{kind: KindOther, nullType: "null.Value[int16]"},
		},
		{
			name: "null byte unsupported",
			expr: nullSelector("Byte"),
			want: ValueType{kind: KindOther, nullType: "null.Byte"},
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
	assert.True(t, IsTime(timeType))
	assert.False(t, IsTime(idType))
	assert.Equal(t, Qualifier(localPkg)(localPkg), "")
	assert.Equal(t, Qualifier(localPkg)(uuidPkg), "uuid")
	assert.Equal(t, Qualifier(localPkg)(nil), "")
}

func nullSelector(name string) *ast.SelectorExpr {
	return &ast.SelectorExpr{X: ast.NewIdent("null"), Sel: ast.NewIdent(name)}
}

func TestValueKindFrom(t *testing.T) {
	basicTests := []struct {
		basic types.BasicKind
		want  ValueKind
	}{
		{basic: types.String, want: KindString},
		{basic: types.Bool, want: KindBool},
		{basic: types.Int, want: KindInt},
		{basic: types.Int8, want: KindInt8},
		{basic: types.Int16, want: KindInt16},
		{basic: types.Int32, want: KindInt32},
		{basic: types.Int64, want: KindInt64},
		{basic: types.Uint, want: KindUint},
		{basic: types.Uint8, want: KindUint8},
		{basic: types.Uint16, want: KindUint16},
		{basic: types.Uint32, want: KindUint32},
		{basic: types.Uint64, want: KindUint64},
		{basic: types.Float32, want: KindFloat32},
		{basic: types.Float64, want: KindFloat64},
		{basic: types.Uintptr, want: KindOther},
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
		{expr: ast.NewIdent("int8"), want: KindInt8},
		{expr: ast.NewIdent("int16"), want: KindInt16},
		{expr: ast.NewIdent("int32"), want: KindInt32},
		{expr: ast.NewIdent("int64"), want: KindInt64},
		{expr: ast.NewIdent("uint"), want: KindUint},
		{expr: ast.NewIdent("uint8"), want: KindUint8},
		{expr: ast.NewIdent("uint16"), want: KindUint16},
		{expr: ast.NewIdent("uint32"), want: KindUint32},
		{expr: ast.NewIdent("uint64"), want: KindUint64},
		{expr: ast.NewIdent("float32"), want: KindFloat32},
		{expr: ast.NewIdent("float64"), want: KindFloat64},
		{expr: ast.NewIdent("UUID"), want: KindUUID},
		{expr: &ast.SelectorExpr{X: ast.NewIdent("uuid"), Sel: ast.NewIdent("UUID")}, want: KindUUID},
		{expr: &ast.SelectorExpr{X: ast.NewIdent("time"), Sel: ast.NewIdent("Time")}, want: KindTime},
		{expr: &ast.SelectorExpr{X: ast.NewIdent("other"), Sel: ast.NewIdent("Time")}, want: KindOther},
		{expr: &ast.StarExpr{X: ast.NewIdent("int")}, want: KindInt},
		{expr: ast.NewIdent("uintptr"), want: KindOther},
	}

	for _, test := range exprTests {
		assert.Equal(t, KindFromExpr(test.expr), test.want)
	}
}
