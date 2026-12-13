package oas

import (
	"testing"

	"github.com/guregu/null/v6"
	"github.com/samuelsih/golib/assert"
)

type createBody struct {
	Name  string      `json:"name"`
	CPU   int         `json:"cpu"`
	Tags  []string    `json:"tags"`
	Owner null.String `json:"owner"`
}

type createRequest struct {
	Body createBody `parse:"json"`
}

func (r createRequest) DefineReqSchema(schema ReqSchema) {
	schema.Define(ReqPropDefinition(r.Body.Name).
		Required(true).
		Description("Display name").
		Example("name", "worker"),
	)
	schema.Define(ReqPropDefinition(r.Body.CPU).
		Required(true).
		Minimum(1),
	)
	schema.Define(ReqPropDefinition(r.Body.Tags))
	schema.Define(ReqPropDefinition(r.Body.Owner))
}

func TestRouterAddsRequestBody(t *testing.T) {
	router := New(OAInfo{Title: "test", Version: "1"})

	router.Post("/", func(Ctx[createRequest]) (StringResp, error) {
		return "", nil
	}, Operation{})

	doc, err := router.OpenAPIDoc()
	assert.NoError(t, err)

	body := doc.Paths["/"].Value.Post.V.RequestBody.Value
	assert.NotNil(t, body)
	if body == nil {
		return
	}

	assert.True(t, body.Required)

	schema := body.Content["application/json"].Schema.Value
	assert.NotNil(t, schema)
	if schema == nil {
		return
	}

	assert.Equal(t, schema.Type, OAStrings{"object"})
	assert.Equal(t, len(schema.Properties), 4)
	assert.Equal(t, schema.Required, []string{"cpu", "name"})

	name := schema.Properties["name"].Value
	assert.NotNil(t, name)
	if name == nil {
		return
	}

	assert.Equal(t, name.Type, OAStrings{"string"})
	assert.Equal(t, name.Description, "Display name")
	assert.Equal(t, name.Examples, []any{"worker"})

	cpu := schema.Properties["cpu"].Value
	assert.NotNil(t, cpu)
	if cpu == nil {
		return
	}

	assert.Equal(t, cpu.Type, OAStrings{"integer"})
	assert.Equal(t, cpu.Minimum, null.FloatFrom(1))

	tags := schema.Properties["tags"].Value
	assert.NotNil(t, tags)
	if tags == nil {
		return
	}

	assert.Equal(t, tags.Type, OAStrings{"array"})
	assert.NotNil(t, tags.Items.Value)
	if tags.Items.Value == nil {
		return
	}

	assert.Equal(t, tags.Items.Value.Type, OAStrings{"string"})

	owner := schema.Properties["owner"].Value
	assert.NotNil(t, owner)
	if owner == nil {
		return
	}

	assert.Equal(t, owner.Type, OAStrings{"string", "null"})
}

type optionalBodyRequest struct {
	Body *createBody `parse:"json"`
}

func (r optionalBodyRequest) DefineReqSchema(schema ReqSchema) {
	schema.Define(ReqPropDefinition(createBody{}.Name))
}

func TestRouterOptionalRequestBody(t *testing.T) {
	router := New(OAInfo{Title: "test", Version: "1"})

	router.Post("/", func(Ctx[optionalBodyRequest]) (StringResp, error) {
		return "", nil
	}, Operation{})

	doc, err := router.OpenAPIDoc()
	assert.NoError(t, err)

	body := doc.Paths["/"].Value.Post.V.RequestBody.Value
	assert.NotNil(t, body)
	if body == nil {
		return
	}

	assert.False(t, body.Required)
}

type machineBody struct {
	CPU int `json:"cpu"`
	RAM int `json:"ram"`
}

type machineRequest struct {
	Body machineBody `parse:"json"`
}

func (r machineRequest) DefineReqSchema(schema ReqSchema) {
	schema.Define(ReqPropDefinition(r.Body.CPU))
	schema.Define(ReqPropDefinition(r.Body.RAM))
}

func TestRequestBodySameTypeFields(t *testing.T) {
	router := New(OAInfo{Title: "test", Version: "1"})

	router.Post("/", func(Ctx[machineRequest]) (StringResp, error) {
		return "", nil
	}, Operation{})

	doc, err := router.OpenAPIDoc()
	assert.NoError(t, err)

	body := doc.Paths["/"].Value.Post.V.RequestBody.Value
	assert.NotNil(t, body)
	if body == nil {
		return
	}

	schema := body.Content["application/json"].Schema.Value
	assert.NotNil(t, schema)
	if schema == nil {
		return
	}

	assert.NotNil(t, schema.Properties["cpu"].Value)
	assert.NotNil(t, schema.Properties["ram"].Value)
}

func TestRouterWithoutRequestBody(t *testing.T) {
	router := New(OAInfo{Title: "test", Version: "1"})

	router.Get("/", func(Ctx[definerRequest]) (StringResp, error) {
		return "", nil
	}, Operation{})

	doc, err := router.OpenAPIDoc()
	assert.NoError(t, err)
	assert.Nil(t, doc.Paths["/"].Value.Get.V.RequestBody.Value)
}

type parseOnlyRequest struct {
	Body createBody `parse:"json"`
}

func TestRouterIgnoresParseTagWithoutDefiner(t *testing.T) {
	router := New(OAInfo{Title: "test", Version: "1"})

	router.Post("/", func(Ctx[parseOnlyRequest]) (StringResp, error) {
		return "", nil
	}, Operation{})

	doc, err := router.OpenAPIDoc()
	assert.NoError(t, err)
	assert.Nil(t, doc.Paths["/"].Value.Post.V.RequestBody.Value)
	assert.False(t, doc.Components.Valid)
}
