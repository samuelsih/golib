package oas

import "github.com/guregu/null/v6"

// Op describes the operation metadata for a route. Request and response
// details are derived from the route's handler types.
type Op struct {
	Tags         []string
	Summary      string
	Description  string
	ExternalDocs null.Value[ExternalDocumentation]
	OperationID  string
	Callbacks    map[string]RefT[Callback]
	Deprecated   bool
	Security     []SecurityRequirement
	Servers      []Server
	Extensions   map[string]any
}

func (o Op) OpenAPIOperation() Operation {
	op := Operation{
		Tags:       o.Tags,
		Callbacks:  o.Callbacks,
		Security:   o.Security,
		Servers:    o.Servers,
		Extensions: o.Extensions,
	}

	if o.Summary != "" {
		op.Summary = null.StringFrom(o.Summary)
	}
	if o.Description != "" {
		op.Description = null.StringFrom(o.Description)
	}
	op.ExternalDocs = o.ExternalDocs
	if o.OperationID != "" {
		op.OperationID = null.StringFrom(o.OperationID)
	}
	if o.Deprecated {
		op.Deprecated = null.BoolFrom(true)
	}

	return op
}
