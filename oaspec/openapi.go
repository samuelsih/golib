package oas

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

type OpenAPIObject struct {
	OpenAPI string `json:"openapi"`
	Info    `json:"info"`
	Paths   Paths `json:"paths"`
	WithServers
	WithSecurityRequirement
	WithTags
	Components `json:"components"`
}

type ExternalDoc struct {
	Description string `json:"description,omitzero"`
	URL         string `json:"url,omitzero"`
}
