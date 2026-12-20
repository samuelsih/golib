package websrv

import (
	"testing"

	"github.com/guregu/null/v6"
	"github.com/samuelsih/golib/assert"
	"github.com/samuelsih/golib/oaspec"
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

func (r *createRequest) DefineReqSchema(schema *ReqSchema) {
	body := schema.Body()
	body.FieldFor(&r.Body.Name).
		Required().
		Description("Display name").
		NamedExample("name", "worker")
	body.FieldFor(&r.Body.CPU).
		Required().
		Minimum(1)
	body.FieldFor(&r.Body.Tags)
	body.FieldFor(&r.Body.Owner)
}

func TestRouterAddsRequestBody(t *testing.T) {
	router := New(testInfo("test", "1"))

	router.Post("/", func(Ctx[createRequest]) (StringResp, error) {
		return "", nil
	}, Operation{})

	doc, err := router.OpenAPIDoc()
	assert.NoError(t, err)

	operation := doc.Paths.Paths["/"].Operations[oaspec.POST]
	assert.True(t, operation.RequestBody.Valid)

	body := operation.RequestBody.V
	assert.True(t, body.Required)

	schema := body.Content["application/json"].Schema.V
	assert.Equal(t, schema.Type, oaspec.Types{oaspec.TypeObject})
	assert.Equal(t, len(schema.Properties), 4)
	assert.Equal(t, schema.Required, []string{"cpu", "name"})

	name := schema.Properties["name"]
	assert.NotNil(t, name)
	if name == nil {
		return
	}

	assert.Equal(t, name.Type, oaspec.Types{oaspec.TypeString})
	assert.Equal(t, name.Description, "Display name")
	assert.Equal(t, name.Examples, []any{"worker"})

	cpu := schema.Properties["cpu"]
	assert.NotNil(t, cpu)
	if cpu == nil {
		return
	}

	assert.Equal(t, cpu.Type, oaspec.Types{oaspec.TypeInteger})
	assert.Equal(t, cpu.Minimum, null.FloatFrom(1))

	tags := schema.Properties["tags"]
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

	owner := schema.Properties["owner"]
	assert.NotNil(t, owner)
	if owner == nil {
		return
	}

	assert.Equal(t, owner.Type, oaspec.Types{oaspec.TypeString, oaspec.TypeNull})
}

type optionalBodyRequest struct {
	Body *createBody `parse:"json"`
}

func (r *optionalBodyRequest) DefineReqSchema(schema *ReqSchema) {
	schema.Body().FieldFor(&r.Body.Name)
}

func TestRouterOptionalRequestBody(t *testing.T) {
	router := New(testInfo("test", "1"))

	router.Post("/", func(Ctx[optionalBodyRequest]) (StringResp, error) {
		return "", nil
	}, Operation{})

	doc, err := router.OpenAPIDoc()
	assert.NoError(t, err)

	operation := doc.Paths.Paths["/"].Operations[oaspec.POST]
	assert.True(t, operation.RequestBody.Valid)
	assert.False(t, operation.RequestBody.V.Required)
}

type machineBody struct {
	CPU int `json:"cpu"`
	RAM int `json:"ram"`
}

type machineRequest struct {
	Body machineBody `parse:"json"`
}

func (r *machineRequest) DefineReqSchema(schema *ReqSchema) {
	schema.Body().FieldFor(&r.Body.CPU)
	schema.Body().FieldFor(&r.Body.RAM)
}

func TestRequestBodySameTypeFields(t *testing.T) {
	router := New(testInfo("test", "1"))

	router.Post("/", func(Ctx[machineRequest]) (StringResp, error) {
		return "", nil
	}, Operation{})

	doc, err := router.OpenAPIDoc()
	assert.NoError(t, err)

	operation := doc.Paths.Paths["/"].Operations[oaspec.POST]
	assert.True(t, operation.RequestBody.Valid)

	schema := operation.RequestBody.V.Content["application/json"].Schema.V
	assert.NotNil(t, schema.Properties["cpu"])
	assert.NotNil(t, schema.Properties["ram"])
}

func TestRouterWithoutRequestBody(t *testing.T) {
	router := New(testInfo("test", "1"))

	router.Get("/", func(Ctx[definerRequest]) (StringResp, error) {
		return "", nil
	}, Operation{})

	doc, err := router.OpenAPIDoc()
	assert.NoError(t, err)
	assert.False(t, doc.Paths.Paths["/"].Operations[oaspec.GET].RequestBody.Valid)
}

type parseOnlyRequest struct {
	Body createBody `parse:"json"`
}

func TestRouterIgnoresParseTagWithoutDefiner(t *testing.T) {
	router := New(testInfo("test", "1"))

	router.Post("/", func(Ctx[parseOnlyRequest]) (StringResp, error) {
		return "", nil
	}, Operation{})

	doc, err := router.OpenAPIDoc()
	assert.NoError(t, err)
	assert.False(t, doc.Paths.Paths["/"].Operations[oaspec.POST].RequestBody.Valid)
	assert.Equal(t, len(doc.Components.Parameters), 0)
	assert.Equal(t, len(doc.Components.Responses), 0)
}
