package oas

import "github.com/guregu/null/v6"

// Operation describes the operation metadata for a route. Request and response
// details are derived from the route's handler types.
type Operation struct {
	Tags         []string
	Summary      string
	Description  string
	ExternalDocs null.Value[OAExternalDocumentation]
	OperationID  string
	Callbacks    map[string]OARefT[OACallback]
	Deprecated   bool
	Security     []OASecurityRequirement
	Servers      []OAServer
	Extensions   map[string]any
}

func (o Operation) OpenAPIOperation() OAOperation {
	return OAOperation{
		Tags:         o.Tags,
		Summary:      o.Summary,
		Description:  o.Description,
		ExternalDocs: o.ExternalDocs,
		OperationID:  o.OperationID,
		Callbacks:    o.Callbacks,
		Deprecated:   o.Deprecated,
		Security:     o.Security,
		Servers:      o.Servers,
		Extensions:   o.Extensions,
	}
}
