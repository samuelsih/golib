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

type responseUser struct {
	ID    int      `json:"id"`
	Name  string   `json:"name"`
	Email *string  `json:"email,omitempty"`
	Tags  []string `json:"tags,omitempty"`
}

func (u *responseUser) DefineRespSchema(s *RespSchema) {
	s.Body().FieldFor(&u.ID).Description("user identifier")
}

func TestRouterInfersJSONResponseBody(t *testing.T) {
	router := New(testInfo("test", "1"))

	router.Get("/", func(Ctx[definerRequest]) (JSONResp[responseUser], error) {
		return JSONResp[responseUser]{}, nil
	}, Operation{})

	doc, err := router.OpenAPIDoc()
	assert.NoError(t, err)

	userSchema := doc.Components.Schemas["responseUser"]
	assert.NotNil(t, userSchema)
	if userSchema == nil {
		return
	}

	assert.Equal(t, userSchema.Type, oaspec.Types{oaspec.TypeObject})
	assert.Equal(t, userSchema.Required, []string{"id", "name"})
	assert.Equal(t, len(userSchema.Properties), 4)

	id := userSchema.Properties["id"]
	assert.NotNil(t, id)
	if id == nil {
		return
	}
	assert.Equal(t, id.Type, oaspec.Types{oaspec.TypeInteger})
	assert.Equal(t, id.Description, "user identifier")

	email := userSchema.Properties["email"]
	assert.NotNil(t, email)
	if email == nil {
		return
	}
	assert.Equal(t, email.Type, oaspec.Types{oaspec.TypeString, oaspec.TypeNull})

	tags := userSchema.Properties["tags"]
	assert.NotNil(t, tags)
	if tags == nil {
		return
	}
	assert.Equal(t, tags.Type, oaspec.Types{oaspec.TypeArray})
	assert.NotNil(t, tags.Items)
	if tags.Items == nil {
		return
	}
	assert.Equal(t, tags.Items.Type, oaspec.Types{oaspec.TypeString})

	assert.Equal(t, len(doc.Components.Responses), 0)

	operation := doc.Paths.Paths["/"].Operations[oaspec.GET]
	response := operation.Responses.Responses["200"]
	assert.NotNil(t, response)
	if response == nil {
		return
	}
	assert.Equal(t, response.Ref, "")
	assert.Equal(t, response.Description, http.StatusText(http.StatusOK))
	assert.Equal(t, response.Content["application/json"].Schema.V.Ref, "#/components/schemas/responseUser")

	assert.Equal(t, len(doc.Paths.Paths["/"].Operations[oaspec.GET].Parameters), 1)
}

type responseAddress struct {
	Street string `json:"street"`
}

type responseProfile struct {
	Address responseAddress `json:"address"`
}

func (p *responseProfile) DefineRespSchema(s *RespSchema) {
	s.Body().FieldFor(&p.Address).Description("mailing address")
}

func TestRouterAddsDescriptionToReferencedSchema(t *testing.T) {
	router := New(testInfo("test", "1"))

	router.Get("/profile", func(Ctx[definerRequest]) (JSONResp[responseProfile], error) {
		return JSONResp[responseProfile]{}, nil
	}, Operation{})

	doc, err := router.OpenAPIDoc()
	assert.NoError(t, err)

	profile := doc.Components.Schemas["responseProfile"]
	assert.NotNil(t, profile)
	if profile == nil {
		return
	}

	address := profile.Properties["address"]
	assert.NotNil(t, address)
	if address == nil {
		return
	}
	assert.Equal(t, address.Ref, "#/components/schemas/responseAddress")
	assert.Equal(t, address.Description, "mailing address")
}

type meResponse struct {
	JSONResp[responseUser]
	Session   http.Cookie `cookie:"session"`
	RequestID string      `header:"X-Request-Id"`
}

func (r *meResponse) DefineRespSchema(s *RespSchema) {
	s.Description("current user")

	s.HeaderFor(&r.RequestID).
		Description("request identifier")
	s.CookieFor(&r.Session).
		Description("session cookie")
}

func TestRouterReusesPayloadSchemaInWrapper(t *testing.T) {
	router := New(testInfo("test", "1"))

	router.Get("/me", func(Ctx[definerRequest]) (meResponse, error) {
		return meResponse{}, nil
	}, Operation{})

	doc, err := router.OpenAPIDoc()
	assert.NoError(t, err)

	userSchema := doc.Components.Schemas["responseUser"]
	assert.NotNil(t, userSchema)
	if userSchema == nil {
		return
	}
	assert.Equal(t, userSchema.Properties["id"].Description, "user identifier")

	response := doc.Components.Responses["meResponse"]
	assert.NotNil(t, response)
	if response == nil {
		return
	}

	assert.Equal(t, response.Description, "current user")
	assert.Equal(t, response.Content["application/json"].Schema.V.Ref, "#/components/schemas/responseUser")

	requestID := response.Headers["X-Request-Id"]
	assert.NotNil(t, requestID)
	if requestID == nil {
		return
	}
	assert.Equal(t, requestID.Description, "request identifier")
	assert.True(t, requestID.Required)
	assert.True(t, requestID.Schema.Valid)
	if requestID.Schema.Valid {
		assert.Equal(t, requestID.Schema.V.Type, oaspec.Types{oaspec.TypeString})
	}

	session := response.Headers["Set-Cookie"]
	assert.NotNil(t, session)
	if session == nil {
		return
	}
	assert.Equal(t, session.Description, "session cookie")
	assert.True(t, session.Schema.Valid)
	assert.Equal(t, session.Schema.V.Type, oaspec.Types{oaspec.TypeString})

	responses := doc.Paths.Paths["/me"].Operations[oaspec.GET].Responses.Responses
	assert.Equal(t, responses["200"].Ref, "#/components/responses/meResponse")
}

type autoEnvelopeResponse struct {
	JSONResp[responseUser]
	RequestID string      `header:"X-Request-Id"`
	Session   http.Cookie `cookie:"session"`
}

func TestRouterInfersWrapperHeadersAndCookies(t *testing.T) {
	router := New(testInfo("test", "1"))

	router.Get("/auto", func(Ctx[definerRequest]) (autoEnvelopeResponse, error) {
		return autoEnvelopeResponse{}, nil
	}, Operation{})

	doc, err := router.OpenAPIDoc()
	assert.NoError(t, err)

	response := doc.Components.Responses["autoEnvelopeResponse"]
	assert.NotNil(t, response)
	if response == nil {
		return
	}
	assert.Equal(t, response.Description, http.StatusText(http.StatusOK))

	requestID := response.Headers["X-Request-Id"]
	assert.NotNil(t, requestID)
	if requestID == nil {
		return
	}
	assert.True(t, requestID.Required)
	assert.True(t, requestID.Schema.Valid)
	assert.Equal(t, requestID.Schema.V.Type, oaspec.Types{oaspec.TypeString})

	session := response.Headers["Set-Cookie"]
	assert.NotNil(t, session)
	if session == nil {
		return
	}
	assert.Equal(t, session.Description, "session")
	assert.True(t, session.Schema.Valid)
	assert.Equal(t, session.Schema.V.Type, oaspec.Types{oaspec.TypeString})
	assert.Equal(t, response.Content["application/json"].Schema.V.Ref, "#/components/schemas/responseUser")
}

type responseNode struct {
	Name string        `json:"name"`
	Next *responseNode `json:"next,omitempty"`
}

func TestRouterInfersRecursiveResponseSchema(t *testing.T) {
	router := New(testInfo("test", "1"))

	router.Get("/node", func(Ctx[definerRequest]) (JSONResp[responseNode], error) {
		return JSONResp[responseNode]{}, nil
	}, Operation{})

	doc, err := router.OpenAPIDoc()
	assert.NoError(t, err)

	nodeSchema := doc.Components.Schemas["responseNode"]
	assert.NotNil(t, nodeSchema)
	if nodeSchema == nil {
		return
	}
	assert.Equal(t, nodeSchema.Required, []string{"name"})

	next := nodeSchema.Properties["next"]
	assert.NotNil(t, next)
	if next == nil {
		return
	}
	assert.Equal(t, len(next.AnyOf), 2)
	if len(next.AnyOf) != 2 {
		return
	}
	assert.Equal(t, next.AnyOf[0].Ref, "#/components/schemas/responseNode")
	assert.Equal(t, next.AnyOf[1].Type, oaspec.Types{oaspec.TypeNull})
}

func TestRouterInfersResponseArray(t *testing.T) {
	router := New(testInfo("test", "1"))

	router.Get("/users", func(Ctx[definerRequest]) (JSONResp[[]responseUser], error) {
		return JSONResp[[]responseUser]{}, nil
	}, Operation{})

	doc, err := router.OpenAPIDoc()
	assert.NoError(t, err)

	operation := doc.Paths.Paths["/users"].Operations[oaspec.GET]
	schema := operation.Responses.Responses["200"].Content["application/json"].Schema.V
	assert.Equal(t, schema.Type, oaspec.Types{oaspec.TypeArray})
	assert.NotNil(t, schema.Items)
	if schema.Items == nil {
		return
	}
	assert.Equal(t, schema.Items.Ref, "#/components/schemas/responseUser")
	assert.NotNil(t, doc.Components.Schemas["responseUser"])
}

type definerResponse struct {
	RequestID string `header:"x-request-id"`
	Limit     int    `header:"x-ratelimit-limit"`
}

func (definerResponse) WriteResponse(http.ResponseWriter, *http.Request) error {
	return nil
}

func (r *definerResponse) DefineRespSchema(s *RespSchema) {
	s.Description("created")

	s.HeaderFor(&r.RequestID).
		Description("request identifier").
		Required()

	s.HeaderFor(&r.Limit).
		Default(100).
		Example(100)

	s.Content("application/json").Schema(oaspec.ObjectOf(nil))
}

func TestRouterAddsComponentResponses(t *testing.T) {
	router := New(testInfo("test", "1"))

	router.Get("/", func(Ctx[definerRequest]) (definerResponse, error) {
		return definerResponse{}, nil
	}, Operation{SuccessStatus: http.StatusCreated})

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
	assert.NotNil(t, responses["201"])
	if responses["201"] == nil {
		return
	}

	assert.Equal(t, responses["201"].Ref, "#/components/responses/definerResponse")
}

func TestNewRespSchemaInfersEmbeddedResponder(t *testing.T) {
	schema := NewRespSchema(&meResponse{})
	assert.NoError(t, schema.Err())

	response := schema.ToResponse()
	assert.NotNil(t, response.Content["application/json"])
	if response.Content["application/json"] == nil {
		return
	}
	assert.Equal(t, response.Content["application/json"].Schema.V.Ref, "#/components/schemas/responseUser")
	assert.NotNil(t, response.Headers["X-Request-Id"])
	assert.NotNil(t, response.Headers["Set-Cookie"])
}

func TestNewRespSchema(t *testing.T) {
	schema := NewRespSchema(&definerResponse{RequestID: "abc"})
	assert.NoError(t, schema.Err())

	response := schema.ToResponse()
	assert.NotNil(t, response)
	if response == nil {
		return
	}

	assert.Equal(t, response.Description, "created")
	assert.Equal(t, len(response.Headers), 2)

	requestID := response.Headers["x-request-id"]
	assert.NotNil(t, requestID)
	if requestID == nil {
		return
	}

	assert.Equal(t, requestID.Description, "request identifier")
	assert.True(t, requestID.Required)
	assert.True(t, requestID.Schema.Valid)

	limit := response.Headers["x-ratelimit-limit"]
	assert.NotNil(t, limit)
	if limit == nil {
		return
	}

	assert.True(t, limit.Schema.Valid)
	if limit.Schema.Valid {
		assert.Equal(t, limit.Schema.V.Default, 100)
	}
	assert.Equal(t, limit.Example, 100)
	assert.True(t, response.Content["application/json"].Schema.Valid)
}

func TestNewRespSchemaNilPointer(t *testing.T) {
	var definer *definerResponse

	schema := NewRespSchema(definer)
	response := schema.ToResponse()
	assert.NotNil(t, response)
	if response == nil {
		return
	}
	assert.NotNil(t, response.Headers["x-request-id"])
}

func TestNewRespSchemaNil(t *testing.T) {
	schema := NewRespSchema(nil)
	response := schema.ToResponse()
	assert.NotNil(t, response)
	if response == nil {
		return
	}
	assert.Equal(t, len(response.Headers), 0)
	assert.Equal(t, response.Description, http.StatusText(http.StatusOK))
}

type emptyResponse struct{}

func (*emptyResponse) DefineRespSchema(*RespSchema) {}

func TestRespSchemaHeadersChain(t *testing.T) {
	schema := NewRespSchema(&emptyResponse{})

	schema.Header("x-request-id").
		Description("request identifier").
		Required()

	response := schema.ToResponse()
	header := response.Headers["x-request-id"]
	assert.NotNil(t, header)
	if header == nil {
		return
	}

	assert.Equal(t, header.Description, "request identifier")
	assert.True(t, header.Required)
}
