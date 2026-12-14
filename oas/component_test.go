package oas

import (
	"net/http"
	"testing"

	"github.com/samuelsih/golib/assert"
	"github.com/samuelsih/golib/oaspec"
)

type queryRequest struct {
	Name string `query:"name"`
}

func (*queryRequest) DefineReqSchema(*ReqSchema) {}

type pathRequest struct {
	ID int `path:"id"`
}

func (*pathRequest) DefineReqSchema(*ReqSchema) {}

type headerRequest struct {
	Authorization string `header:"authorization"`
}

func (*headerRequest) DefineReqSchema(*ReqSchema) {}

type cookieRequest struct {
	Session string `cookie:"session"`
}

func (*cookieRequest) DefineReqSchema(*ReqSchema) {}

func TestRequestParameters(t *testing.T) {
	tests := []struct {
		name     string
		request  RequestDefiner
		register func(*ReqSchema)
		want     oaspec.Position
		param    string
	}{
		{
			name:    "query",
			request: &queryRequest{},
			register: func(schema *ReqSchema) {
				schema.QueryParam("name")
			},
			want:  oaspec.PositionQuery,
			param: "query.name",
		},
		{
			name:    "path",
			request: &pathRequest{},
			register: func(schema *ReqSchema) {
				schema.Path("id")
			},
			want:  oaspec.PositionPath,
			param: "path.id",
		},
		{
			name:    "header",
			request: &headerRequest{},
			register: func(schema *ReqSchema) {
				schema.Header("authorization")
			},
			want:  oaspec.PositionHeader,
			param: "header.authorization",
		},
		{
			name:    "cookie",
			request: &cookieRequest{},
			register: func(schema *ReqSchema) {
				schema.Cookie("session")
			},
			want:  oaspec.PositionCookie,
			param: "cookie.session",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			schema := NewReqSchema(test.request)
			test.register(&schema)
			assert.NoError(t, schema.Err())

			parameter := schema.ParameterComponents()[test.param]
			assert.NotNil(t, parameter)
			if parameter == nil {
				return
			}

			assert.Equal(t, parameter.In, test.want)
			assert.True(t, parameter.Schema.Valid)
		})
	}
}

func TestRouterAddsComponentParameters(t *testing.T) {
	router := New(testInfo("test", "1"))

	router.Get("/", func(Ctx[definerRequest]) (StringResp, error) {
		return "", nil
	}, Operation{})

	doc, err := router.OpenAPIDoc()
	assert.NoError(t, err)

	parameter := doc.Components.Parameters["query.name"]
	assert.NotNil(t, parameter)
	if parameter == nil {
		return
	}

	assert.Equal(t, parameter.Name, "name")
	assert.Equal(t, parameter.In, oaspec.PositionQuery)
	assert.True(t, parameter.Schema.Valid)
	assert.Equal(t, parameter.Schema.V.Type, oaspec.Types{oaspec.TypeString})

	parameters := doc.Paths.Paths["/"].Operations[oaspec.GET].Parameters
	assert.Equal(t, len(parameters), 1)
	assert.Equal(t, parameters[0].Ref, "#/components/parameters/query.name")
}

func TestToParametersPathRequired(t *testing.T) {
	schema := NewReqSchema(&pathRequest{})
	schema.Path("id")

	parameter := schema.ParameterComponents()["path.id"]
	assert.NotNil(t, parameter)
	if parameter == nil {
		return
	}

	assert.True(t, parameter.Required)
}

type sameNameRequest struct {
	Header string `header:"foo"`
	Query  string `query:"foo"`
}

func (*sameNameRequest) DefineReqSchema(*ReqSchema) {}

func TestSameNameDifferentLocation(t *testing.T) {
	schema := NewReqSchema(&sameNameRequest{})
	schema.Header("foo")
	schema.QueryParam("foo")

	parameters := schema.ParameterComponents()
	assert.Equal(t, len(parameters), 2)
	assert.NotNil(t, parameters["header.foo"])
	assert.NotNil(t, parameters["query.foo"])

	references := schema.ParameterReferences()
	assert.Equal(t, len(references), 2)
	assert.Equal(t, references[0].Ref, "#/components/parameters/header.foo")
	assert.Equal(t, references[1].Ref, "#/components/parameters/query.foo")
}

type duplicateQueryRequest struct {
	First  string `query:"first"`
	Second string `query:"second"`
}

func (*duplicateQueryRequest) DefineReqSchema(*ReqSchema) {}

func TestMissingParameterField(t *testing.T) {
	schema := NewReqSchema(&duplicateQueryRequest{})
	schema.QueryParam("missing")
	assert.NotNil(t, schema.Err())
}

type definerRequest struct {
	Name string `query:"name"`
}

func (r *definerRequest) DefineReqSchema(schema *ReqSchema) {
	schema.QueryParamFor(&r.Name)
}

func TestRouterAddsComponentResponses(t *testing.T) {
	router := New(testInfo("test", "1"))

	router.Get("/", func(Ctx[definerRequest]) (definerResponse, error) {
		return definerResponse{}, nil
	}, Operation{})

	doc, err := router.OpenAPIDoc()
	assert.NoError(t, err)

	response := doc.Components.Responses["definerResponse"]
	assert.NotNil(t, response)
	if response == nil {
		return
	}

	assert.Equal(t, response.Description, "created")

	responses := doc.Paths.Paths["/"].Operations[oaspec.GET].Responses.Responses
	assert.Equal(t, len(responses), 1)
	assert.NotNil(t, responses["200"])
	if responses["200"] == nil {
		return
	}

	assert.Equal(t, responses["200"].Ref, "#/components/responses/definerResponse")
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

	s.Content("application/json", oaspec.NewMediaTypeWithSchema(oaspec.ObjectOf(nil)))
}

func TestNewRespSchema(t *testing.T) {
	schema := NewRespSchema(definerResponse{RequestID: "abc"})

	headers := schema.ToHeaders()
	assert.Equal(t, len(headers), 2)

	requestID := headers["x-request-id"]
	assert.NotNil(t, requestID)
	if requestID == nil {
		return
	}

	assert.Equal(t, requestID.Description, "request identifier")
	assert.True(t, requestID.Required)

	limit := headers["x-ratelimit-limit"]
	assert.NotNil(t, limit)
	if limit == nil {
		return
	}

	assert.True(t, limit.Schema.Valid)
	assert.Equal(t, limit.Schema.V.Default, 100)
	assert.Equal(t, len(limit.Examples), 1)

	response := schema.ToResponse()
	assert.NotNil(t, response)
	if response == nil {
		return
	}

	assert.Equal(t, response.Description, "created")
	assert.Equal(t, len(response.Headers), 2)
	assert.True(t, response.Content["application/json"].Schema.Valid)
}

func TestNewRespSchemaNilPointer(t *testing.T) {
	var definer *definerResponse

	schema := NewRespSchema(definer)
	assert.NotNil(t, schema.ToResponse())
	assert.NotNil(t, schema.ToHeaders()["x-request-id"])
}

func TestNewRespSchemaNil(t *testing.T) {
	schema := NewRespSchema(nil)
	assert.NotNil(t, schema.ToResponse())
	assert.Equal(t, len(schema.ToHeaders()), 0)
}

type emptyResponse struct{}

func (emptyResponse) DefineRespSchema(RespSchema) {}

func TestRespSchemaHeadersChain(t *testing.T) {
	schema := NewRespSchema(emptyResponse{})

	schema.Headers("x-request-id", RespPropDefinition("")).
		Description("request identifier").
		Required(true)

	header := schema.ToHeaders()["x-request-id"]
	assert.NotNil(t, header)
	if header == nil {
		return
	}

	assert.Equal(t, header.Description, "request identifier")
	assert.True(t, header.Required)
}
