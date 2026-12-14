package oaspec

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"maps"

	"github.com/guregu/null/v6"
)

func NewOperation(operationId string) *Operation {
	op := &Operation{}
	op.OperationId = operationId
	return op
}

type Operation struct {
	OperationObject
	SpecExtensions
}

func (op Operation) WithTags(tags ...string) *Operation {
	op.Tags = append(op.Tags, tags...)
	return &op
}

func (op Operation) WithSummary(summary string) *Operation {
	op.Summary = summary
	return &op
}

func (op Operation) WithDesc(desc string) *Operation {
	op.Description = desc
	return &op
}

type OperationObject struct {
	Tags         []string                `json:"tags,omitzero"`
	Summary      string                  `json:"summary,omitzero"`
	Description  string                  `json:"description,omitzero"`
	ExternalDocs null.Value[ExternalDoc] `json:"externalDocs,omitzero"`

	OperationId string `json:"operationId"`
	WithParameters
	RequestBody null.Value[RequestBody] `json:"requestBody,omitzero"`
	Responses   Responses               `json:"responses"`
	WithCallbacks
	WithSecurityRequirement
	Deprecated bool `json:"deprecated,omitzero"`
	WithServers
}

func (o *OperationObject) SetRequestBody(rb *RequestBody) {
	o.RequestBody = null.ValueFromPtr(rb)
}

func (o *OperationObject) AddResponse(statusCode int, r *Response) {
	o.Responses.AddResponse(statusCode, r)
}

func (o *OperationObject) SetDefaultResponse(r *Response) {
	o.Responses.SetDefaultResponse(r)
}

type WithCallbacks struct {
	Callbacks map[string]*Callback `json:"callbacks,omitzero"`
}

func (o *WithCallbacks) AddCallback(name string, c *Callback) {
	if c == nil {
		return
	}
	if o.Callbacks == nil {
		o.Callbacks = make(map[string]*Callback)
	}
	o.Callbacks[name] = c
}

func NewCallback(method HttpMethod, rule RuntimeExpression, op *Operation) *Callback {
	pathItem := &PathItem{}
	pathItem.AddOperation(method, op)

	return &Callback{
		CallbackObject: CallbackObject{
			rule: pathItem,
		},
	}
}

type Callback struct {
	Reference
	CallbackObject
	SpecExtensions
}

func (i Callback) MarshalJSON() ([]byte, error) {
	if i.Ref != "" {
		return json.Marshal(i.Reference)
	}

	members := make(map[string]any, len(i.CallbackObject)+len(i.SpecExtensions.Extensions))
	for expression, pathItem := range i.CallbackObject {
		members[string(expression)] = pathItem
	}
	maps.Copy(members, i.SpecExtensions.Extensions)
	return json.Marshal(members, json.Deterministic(true))
}

func (i *Callback) UnmarshalJSON(data []byte) error {
	var members map[string]jsontext.Value
	if err := json.Unmarshal(data, &members); err != nil {
		return err
	}

	i.Reference = Reference{}
	i.CallbackObject = nil
	i.SpecExtensions.Extensions = nil
	if rawRef, ok := members["$ref"]; ok {
		return json.Unmarshal(rawRef, &i.Ref)
	}

	for key, raw := range members {
		if isExtension(key) {
			var value any
			if err := json.Unmarshal(raw, &value); err != nil {
				return err
			}
			i.AddExtension(key, value)
			continue
		}

		var pathItem *PathItem
		if err := json.Unmarshal(raw, &pathItem); err != nil {
			return err
		}
		if i.CallbackObject == nil {
			i.CallbackObject = make(CallbackObject)
		}
		i.CallbackObject[RuntimeExpression(key)] = pathItem
	}
	return nil
}

type CallbackObject map[RuntimeExpression]*PathItem
