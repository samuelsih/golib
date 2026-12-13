package oas

import (
	"net/http"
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

	schema.Define(ReqPropDefinition(sameNameRequest{}.Header))
	schema.Define(ReqPropDefinition(sameNameRequest{}.Query))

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

	schema.Define(ReqPropDefinition(duplicateQueryRequest{}.First))

	binding, ok := schema.ResolveField("")
	assert.True(t, ok)
	assert.Equal(t, binding, FieldBinding{Name: "second", In: OAParameterInQuery})
}

func TestToParametersPathRequired(t *testing.T) {
	schema := ReqSchema{
		typ:   reflect.TypeFor[pathRequest](),
		props: make(map[propKey]prop),
	}

	schema.Define(ReqPropDefinition(0))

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
	s.Define(ReqPropDefinition(r.Name))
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
	assert.NotNil(t, parameter.Schema.Value)
	if parameter.Schema.Value == nil {
		return
	}

	assert.Equal(t, parameter.Schema.Value.Type, OAStrings{"string"})

	parameters := doc.Paths["/"].Value.Get.V.Parameters
	assert.Equal(t, len(parameters), 1)
	assert.NotNil(t, parameters[0].Ref)
	if parameters[0].Ref == nil {
		return
	}

	assert.Equal(t, parameters[0].Ref.Ref, "#/components/parameters/query.name")
}

func TestRouterAddsComponentResponses(t *testing.T) {
	router := New(OAInfo{Title: "test", Version: "1"})

	router.Get("/", func(Ctx[definerRequest]) (definerResponse, error) {
		return definerResponse{}, nil
	}, Operation{})

	doc, err := router.OpenAPIDoc()
	assert.NoError(t, err)
	assert.True(t, doc.Components.Valid)

	response := doc.Components.V.Responses["definerResponse"].Value
	assert.NotNil(t, response)
	if response == nil {
		return
	}

	assert.Equal(t, response.Description, "created")

	responses := doc.Paths["/"].Value.Get.V.Responses
	assert.Equal(t, len(responses), 1)
	assert.NotNil(t, responses["200"].Ref)
	if responses["200"].Ref == nil {
		return
	}

	assert.Equal(t, responses["200"].Ref.Ref, "#/components/responses/definerResponse")
}

type definerResponse struct {
	RequestID string
	Limit     int
}

func (definerResponse) WriteResponse(http.ResponseWriter, *http.Request) error {
	return nil
}

func (r definerResponse) DefineRespSchema(s RespSchema) {
	s.Description("created")

	s.Headers("x-request-id", RespPropDefinition(r.RequestID)).
		Description("request identifier").
		Required(true)

	s.Headers("x-ratelimit-limit", RespPropDefinition(r.Limit)).
		Default(100).
		Example("default", 100)

	s.Content("application/json", OAMediaType{
		Schema: OARefT[OASchema]{Value: &OASchema{Type: OAStrings{"object"}}},
	})
}

func TestNewRespSchema(t *testing.T) {
	schema := NewRespSchema(definerResponse{RequestID: "abc"})

	headers := schema.ToHeaders()
	assert.Equal(t, len(headers), 2)

	requestID := headers["x-request-id"].Value
	assert.NotNil(t, requestID)
	if requestID == nil {
		return
	}

	assert.Equal(t, requestID.Description, "request identifier")
	assert.True(t, requestID.Required)

	limit := headers["x-ratelimit-limit"].Value
	assert.NotNil(t, limit)
	if limit == nil {
		return
	}

	assert.NotNil(t, limit.Schema.Value)
	if limit.Schema.Value == nil {
		return
	}

	assert.Equal(t, limit.Schema.Value.Default, 100)
	assert.Equal(t, len(limit.Examples), 1)

	response := schema.ToResponse().Value
	assert.NotNil(t, response)
	if response == nil {
		return
	}

	assert.Equal(t, response.Description, "created")
	assert.Equal(t, len(response.Headers), 2)
	assert.NotNil(t, response.Content["application/json"].Schema.Value)
}

func TestNewRespSchemaNilPointer(t *testing.T) {
	var definer *definerResponse

	schema := NewRespSchema(definer)
	assert.NotNil(t, schema.ToResponse().Value)
	assert.NotNil(t, schema.ToHeaders()["x-request-id"].Value)
}

func TestNewRespSchemaNil(t *testing.T) {
	schema := NewRespSchema(nil)
	assert.NotNil(t, schema.ToResponse().Value)
	assert.Equal(t, len(schema.ToHeaders()), 0)
}

type emptyResponse struct{}

func (emptyResponse) DefineRespSchema(RespSchema) {}

func TestRespSchemaHeadersChain(t *testing.T) {
	schema := NewRespSchema(emptyResponse{})

	schema.Headers("x-request-id", RespPropDefinition("")).
		Description("request identifier").
		Required(true)

	header := schema.ToHeaders()["x-request-id"].Value
	assert.NotNil(t, header)
	if header == nil {
		return
	}

	assert.Equal(t, header.Description, "request identifier")
	assert.True(t, header.Required)
}
