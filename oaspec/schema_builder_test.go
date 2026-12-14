package oaspec

import (
	"encoding/json/v2"
	"net/http"
	"testing"

	"github.com/guregu/null/v6"
	"github.com/samuelsih/golib/assert"
)

func TestTypes(t *testing.T) {
	g := NewCaseGroup("Types")

	g.It("empty", `{}`, Schema{})
	g.It("single", `{"type":"string"}`, &Schema{Type: Types{TypeString}})
	g.It("nullable", `{"type":["string","null"]}`, &Schema{Type: Types{TypeString, TypeNull}})

	g.Run(t)
}

func TestExclusiveBounds(t *testing.T) {
	g := NewCaseGroup("ExclusiveBounds")

	g.It("bool value", `{"type":"integer","exclusiveMaximum":true,"exclusiveMinimum":true}`, NewSchema(TypeInteger, "").WithValidation(&SchemaValidation{
		ExclusiveMaximum: ExclusiveBool(true),
		ExclusiveMinimum: ExclusiveBool(true),
	}))
	g.It("number value", `{"type":"integer","exclusiveMaximum":10,"exclusiveMinimum":1}`, NewSchema(TypeInteger, "").WithExclusiveMaximum(10).WithExclusiveMinimum(1))

	g.Run(t)
}

func TestSchemaBuilder(t *testing.T) {
	schema := ObjectOf(Props{
		"name": String().
			WithDesc("Pet name").
			WithMinLength(1).
			WithMaxLength(32).
			WithPattern("[a-z]+").
			WithExamples("doggie").
			WithDefault("doggie").
			WithReadOnly(true).
			WithWriteOnly(true).
			WithDeprecated(true),
		"tags": ItemsOf(String()).
			WithMinItems(1).
			WithMaxItems(10).
			WithUniqueItems(true).
			WithMinContains(1).
			WithMaxContains(2),
		"labels": MapOf(String()),
	}, "name").
		WithTitle("Pet").
		WithDesc("A pet").
		WithTypes(TypeObject, TypeNull).
		WithAdditionalProperties(String()).
		WithMinProperties(1).
		WithMaxProperties(10).
		WithEnum("a").
		WithConst("a")

	assert.Equal(t, schema.Title, "Pet")
	assert.Equal(t, schema.Description, "A pet")
	assert.Equal(t, len(schema.Type), 2)
	assert.Equal(t, schema.Type[0], TypeObject)
	assert.Equal(t, schema.Type[1], TypeNull)
	assert.Equal(t, len(schema.Properties), 3)

	name := schema.Properties["name"]
	assert.Equal(t, name.Description, "Pet name")
	assert.Equal(t, name.Examples[0], "doggie")
	assert.Equal(t, name.Default, "doggie")
	assert.Equal(t, name.MinLength.V, uint64(1))
	assert.Equal(t, name.MaxLength.V, uint64(32))
	assert.Equal(t, name.Pattern, "[a-z]+")
	assert.True(t, name.ReadOnly)
	assert.True(t, name.WriteOnly)
	assert.True(t, name.Deprecated)

	tags := schema.Properties["tags"]
	assert.Equal(t, tags.MinItems.V, uint64(1))
	assert.Equal(t, tags.MaxItems.V, uint64(10))
	assert.True(t, tags.UniqueItems)
	assert.Equal(t, tags.MinContains.V, uint64(1))
	assert.Equal(t, tags.MaxContains.V, uint64(2))
	assert.NotNil(t, tags.Items)
	assert.Equal(t, tags.Items.Type[0], TypeString)

	labels := schema.Properties["labels"]
	assert.NotNil(t, labels.AdditionalProperties)
	assert.NotNil(t, labels.AdditionalProperties.Schema)
	assert.Equal(t, labels.AdditionalProperties.Schema.Type[0], TypeString)

	content := String().
		WithContentEncoding("base64").
		WithContentMediaType("application/json").
		WithContentSchema(ObjectOf(nil))
	assert.Equal(t, content.ContentEncoding, "base64")
	assert.Equal(t, content.ContentMediaType, "application/json")
	assert.NotNil(t, content.ContentSchema)

	assert.Equal(t, schema.Const, "a")

	data, err := json.Marshal(schema)
	assert.NoError(t, err)

	var decoded Schema
	err = json.Unmarshal(data, &decoded)
	assert.NoError(t, err)
	assert.Equal(t, len(decoded.Type), 2)
	assert.Equal(t, decoded.Type[1], TypeNull)
	assert.Equal(t, len(decoded.Properties), 3)
	assert.Equal(t, decoded.Properties["name"].Examples[0], "doggie")
}

func TestDocumentReadiness(t *testing.T) {
	doc := NewOpenAPI().WithVersion("3.1.0")
	doc.Title = "Petstore"
	doc.Summary = "Pet API"
	doc.JSONSchemaDialect = "https://json-schema.org/draft/2020-12/schema"
	doc.ExternalDocs = null.ValueFrom(ExternalDoc{URL: "https://example.com"})
	doc.Info.License = null.ValueFrom(LicenseMIT)

	body := ObjectOf(Props{
		"name": String().WithExamples("doggie").WithMinLength(1),
		"tags": ItemsOf(String()).WithMinItems(1),
	})

	requestBody := NewRequestBody("Create a pet", true).
		WithContentType("application/json", NewMediaTypeWithSchema(body))

	op := NewOperation("createPet").
		WithSummary("Create a pet").
		WithDesc("Create a pet").
		WithTags("pets")
	op.SetRequestBody(requestBody)
	op.AddResponse(http.StatusCreated, NewResponse("created"))
	op.Responses.AddResponseCode("4XX", NewResponse("client error"))
	doc.AddOperation(POST, "/pets", op)

	doc.AddWebhook("petCreated", &PathItem{})
	doc.Components.AddPathItem("PetPath", &PathItem{})
	doc.Components.AddParameter("limit", QueryParameter("limit", Integer(), false))
	doc.Components.AddHeader("requestId", NewHeaderWithSchema(String()).
		WithDesc("Request ID").
		WithRequired(true))

	assert.NotNil(t, doc.Components.RefParameter("limit"))
	assert.NotNil(t, doc.Components.RefPathItem("PetPath"))

	ref := &PathItem{
		Ref:            "#/components/pathItems/PetPath",
		RefSummary:     "Pet path",
		RefDescription: "Path to a pet",
	}
	doc.AddPathItem("/ref", ref)

	formBody := NewRequestBody("Upload", false).
		WithContentType("application/x-www-form-urlencoded", NewMediaTypeWithSchema(ObjectOf(Props{
			"name": String(),
		}, "name")))

	assert.NotNil(t, formBody.Content["application/x-www-form-urlencoded"])

	data, err := json.Marshal(doc, json.Deterministic(true))
	assert.NoError(t, err)

	var decoded OpenAPI
	err = json.Unmarshal(data, &decoded)
	assert.NoError(t, err)

	assert.Equal(t, decoded.OpenAPI, "3.1.0")
	assert.NotEqual(t, decoded.JSONSchemaDialect, "")
	assert.NotNil(t, decoded.Webhooks["petCreated"])
	assert.NotNil(t, decoded.Components.PathItems["PetPath"])

	operation := decoded.Paths.Paths["/pets"].Operations[POST]
	assert.NotNil(t, operation)
	assert.NotNil(t, operation.Responses.Responses["4XX"])
	assert.Equal(t, decoded.Paths.Paths["/ref"].Ref, "#/components/pathItems/PetPath")
	assert.Equal(t, decoded.Paths.Paths["/ref"].RefSummary, "Pet path")
}
