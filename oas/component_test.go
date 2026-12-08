package oas

import (
	"reflect"
	"testing"

	"github.com/samuelsih/golib/assert"
)

type queryRequest struct {
	Name string `query:"name"`
}

type pathRequest struct {
	ID int `path:"id"`
}

type headerRequest struct {
	Authorization string `header:"authorization"`
}

type cookieRequest struct {
	Session string `cookie:"session"`
}

func TestResolveField(t *testing.T) {
	tests := []struct {
		name    string
		request any
		field   any
		want    FieldBinding
	}{
		{
			name:    "query",
			request: queryRequest{},
			field:   "",
			want:    FieldBinding{Name: "name", In: OAParameterInQuery},
		},
		{
			name:    "path",
			request: pathRequest{},
			field:   0,
			want:    FieldBinding{Name: "id", In: OAParameterInPath},
		},
		{
			name:    "header",
			request: headerRequest{},
			field:   "",
			want:    FieldBinding{Name: "authorization", In: OAParameterInHeader},
		},
		{
			name:    "cookie",
			request: cookieRequest{},
			field:   "",
			want:    FieldBinding{Name: "session", In: OAParameterInCookie},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			schema := ReqSchema{
				typ:   reflect.TypeOf(test.request),
				props: make(map[propKey]prop),
			}

			binding, ok := schema.ResolveField(test.field)
			assert.True(t, ok)
			assert.Equal(t, binding, test.want)
		})
	}
}

func TestResolveFieldWithoutTag(t *testing.T) {
	schema := ReqSchema{
		typ:   reflect.TypeFor[struct{ Value string }](),
		props: make(map[propKey]prop),
	}

	_, ok := schema.ResolveField("")
	assert.False(t, ok)
}

type sameNameRequest struct {
	Header string `header:"foo"`
	Query  string `query:"foo"`
}

func TestDefineSameNameDifferentLocation(t *testing.T) {
	schema := ReqSchema{
		typ:   reflect.TypeFor[sameNameRequest](),
		props: make(map[propKey]prop),
	}

	schema.Define(PropDefinition(sameNameRequest{}.Header))
	schema.Define(PropDefinition(sameNameRequest{}.Query))

	assert.Equal(t, len(schema.props), 2)

	header, ok := schema.props[propKey{Name: "foo", In: OAParameterInHeader}].(Prop[string])
	assert.True(t, ok)
	assert.Equal(t, header.Name, "foo")
	assert.Equal(t, header.In, OAParameterInHeader)

	query, ok := schema.props[propKey{Name: "foo", In: OAParameterInQuery}].(Prop[string])
	assert.True(t, ok)
	assert.Equal(t, query.Name, "foo")
	assert.Equal(t, query.In, OAParameterInQuery)

	parameters := schema.ToParameters()
	assert.Equal(t, len(parameters), 2)
	assert.NotNil(t, parameters["header.foo"].Value)
	assert.NotNil(t, parameters["query.foo"].Value)
}

type duplicateQueryRequest struct {
	First  string `query:"first"`
	Second string `query:"second"`
}

func TestDefineSkipsUsedField(t *testing.T) {
	schema := ReqSchema{
		typ:   reflect.TypeFor[duplicateQueryRequest](),
		props: make(map[propKey]prop),
	}

	schema.Define(PropDefinition(duplicateQueryRequest{}.First))

	binding, ok := schema.ResolveField("")
	assert.True(t, ok)
	assert.Equal(t, binding, FieldBinding{Name: "second", In: OAParameterInQuery})
}

func TestToParametersPathRequired(t *testing.T) {
	schema := ReqSchema{
		typ:   reflect.TypeFor[pathRequest](),
		props: make(map[propKey]prop),
	}

	schema.Define(PropDefinition(0))

	parameter := schema.ToParameters()["path.id"].Value
	assert.NotNil(t, parameter)
	if parameter == nil {
		return
	}

	assert.True(t, parameter.Required)
}

type definerRequest struct {
	Name string `query:"name"`
}

func (r definerRequest) DefineReqSchema(s ReqSchema) {
	s.Define(PropDefinition(r.Name))
}

func TestRouterAddsComponentParameters(t *testing.T) {
	router := New(OAInfo{Title: "test", Version: "1"})

	router.Get("/", func(Ctx[definerRequest]) (StringResp, error) {
		return "", nil
	}, Operation{})

	doc, err := router.OpenAPIDoc()
	assert.NoError(t, err)
	assert.True(t, doc.Components.Valid)

	parameter := doc.Components.V.Parameters["query.name"].Value
	assert.NotNil(t, parameter)
	if parameter == nil {
		return
	}

	assert.Equal(t, parameter.Name, "name")
	assert.Equal(t, parameter.In, OAParameterInQuery)
}
