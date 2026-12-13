package oas

import (
	"slices"
	"testing"
	"time"

	"github.com/guregu/null/v6"
	"github.com/samuelsih/golib/assert"
)

type createBody struct {
	Name    string      `json:"name" description:"Display name"`
	Count   *int        `json:"count,omitempty"`
	Tags    []string    `json:"tags"`
	Owner   null.String `json:"owner"`
	Created time.Time   `json:"created"`
	Meta    createMeta  `json:"meta"`
}

type createMeta struct {
	Note string `json:"note"`
}

type createRequest struct {
	Body createBody `parse:"json"`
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

	media := body.Content["application/json"]
	assert.NotNil(t, media.Schema.Ref)
	if media.Schema.Ref == nil {
		return
	}

	assert.Equal(t, media.Schema.Ref.Ref, "#/components/schemas/createBody")

	schema := doc.Components.V.Schemas["createBody"].Value
	assert.NotNil(t, schema)
	if schema == nil {
		return
	}

	assert.True(t, slices.Contains(schema.Required, "name"))
	assert.True(t, slices.Contains(schema.Required, "tags"))
	assert.True(t, slices.Contains(schema.Required, "owner"))
	assert.False(t, slices.Contains(schema.Required, "count"))

	name := schema.Properties["name"].Value
	assert.NotNil(t, name)
	if name == nil {
		return
	}

	assert.Equal(t, name.Type, OAStrings{"string"})
	assert.Equal(t, name.Description, "Display name")

	count := schema.Properties["count"].Value
	assert.NotNil(t, count)
	if count == nil {
		return
	}

	assert.True(t, slices.Contains(count.Type, "integer"))
	assert.True(t, slices.Contains(count.Type, "null"))

	created := schema.Properties["created"].Value
	assert.NotNil(t, created)
	if created == nil {
		return
	}

	assert.Equal(t, created.Type, OAStrings{"string"})
	assert.Equal(t, created.Format, "date-time")

	meta := schema.Properties["meta"]
	assert.NotNil(t, meta.Ref)
	if meta.Ref == nil {
		return
	}

	assert.Equal(t, meta.Ref.Ref, "#/components/schemas/createMeta")
	assert.NotNil(t, doc.Components.V.Schemas["createMeta"].Value)
}

type optionalBodyRequest struct {
	Body *createBody `parse:"json"`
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

func TestRouterWithoutRequestBody(t *testing.T) {
	router := New(OAInfo{Title: "test", Version: "1"})

	router.Get("/", func(Ctx[definerRequest]) (StringResp, error) {
		return "", nil
	}, Operation{})

	doc, err := router.OpenAPIDoc()
	assert.NoError(t, err)
	assert.Nil(t, doc.Paths["/"].Value.Get.V.RequestBody.Value)
}
