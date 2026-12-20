package websrv

import (
	"github.com/guregu/null/v6"
	"github.com/samuelsih/golib/oaspec"
)

// Operation describes the operation metadata for a route. Request and response
// details are derived from the route's handler types.
type Operation struct {
	// SuccessStatus is the success response status code. Zero means 200.
	SuccessStatus int
	Tags          []string
	Summary       string
	Description   string
	ExternalDocs  null.Value[oaspec.ExternalDoc]
	OperationID   string
	Callbacks     map[string]*oaspec.Callback
	Deprecated    bool
	Security      []*oaspec.SecurityRequirement
	Servers       []*oaspec.Server
	Extensions    map[string]any
}

func (o Operation) OpenAPIOperation() *oaspec.Operation {
	operation := oaspec.NewOperation(o.OperationID)
	operation.Tags = o.Tags
	operation.Summary = o.Summary
	operation.Description = o.Description
	operation.ExternalDocs = o.ExternalDocs
	operation.Callbacks = o.Callbacks
	operation.Deprecated = o.Deprecated
	operation.Security = o.Security
	operation.Servers = o.Servers

	for key, value := range o.Extensions {
		operation.AddExtension(key, value)
	}

	return operation
}
