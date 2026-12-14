package oaspec

import "github.com/guregu/null/v6"

func NewOpenAPI() *OpenAPI {
	openAPI := &OpenAPI{}
	openAPI.OpenAPI = "3.0.3"
	openAPI.Paths.Paths = map[string]*PathItem{}
	return openAPI
}

type OpenAPI struct {
	OpenAPIObject
	SpecExtensions
}

func (o *OpenAPI) AddOperation(method HttpMethod, path string, op *Operation) {
	o.Paths.AddOperation(method, path, op)
}

func (o *OpenAPI) AddPathItem(path string, item *PathItem) {
	o.Paths.AddPathItem(path, item)
}

func (o *OpenAPI) WithVersion(version string) *OpenAPI {
	o.OpenAPI = version
	return o
}

func (o *OpenAPI) AddWebhook(name string, item *PathItem) {
	if item == nil {
		return
	}
	if o.Webhooks == nil {
		o.Webhooks = make(map[string]*PathItem)
	}
	o.Webhooks[name] = item
}

type OpenAPIObject struct {
	OpenAPI           string `json:"openapi"`
	Info              `json:"info"`
	JSONSchemaDialect string               `json:"jsonSchemaDialect,omitzero"`
	Paths             Paths                `json:"paths"`
	Webhooks          map[string]*PathItem `json:"webhooks,omitzero"`
	WithServers
	WithSecurityRequirement
	WithTags
	Components   `json:"components"`
	ExternalDocs null.Value[ExternalDoc] `json:"externalDocs,omitzero"`
}

type ExternalDoc struct {
	Description string `json:"description,omitzero"`
	URL         string `json:"url,omitzero"`
}
