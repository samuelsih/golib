package oaspec

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"maps"
	"strconv"

	"github.com/guregu/null/v6"
)

type Responses struct {
	ResponsesObject
	SpecExtensions
}

func (i Responses) MarshalJSON() ([]byte, error) {
	members := make(map[string]any, len(i.Responses)+len(i.SpecExtensions.Extensions)+1)
	if i.Default != nil {
		members["default"] = i.Default
	}
	for status, response := range i.Responses {
		members[status] = response
	}
	maps.Copy(members, i.SpecExtensions.Extensions)
	return json.Marshal(members, json.Deterministic(true))
}

func (i *Responses) UnmarshalJSON(data []byte) error {
	var members map[string]jsontext.Value
	if err := json.Unmarshal(data, &members); err != nil {
		return err
	}

	i.Default = nil
	i.Responses = nil
	i.SpecExtensions.Extensions = nil
	for key, raw := range members {
		if key == "default" {
			var response *Response
			if err := json.Unmarshal(raw, &response); err != nil {
				return err
			}
			i.Default = response
			continue
		}
		if isExtension(key) {
			var value any
			if err := json.Unmarshal(raw, &value); err != nil {
				return err
			}
			i.AddExtension(key, value)
			continue
		}

		var response *Response
		if err := json.Unmarshal(raw, &response); err != nil {
			return err
		}
		if i.Responses == nil {
			i.Responses = make(map[string]*Response)
		}
		i.Responses[key] = response
	}
	return nil
}

type ResponsesObject struct {
	Default   *Response
	Responses map[string]*Response
}

func (o *ResponsesObject) SetDefaultResponse(r *Response) {
	if r == nil {
		return
	}
	o.Default = r
}

func (o *ResponsesObject) AddResponse(statusCode int, r *Response) {
	o.AddResponseCode(strconv.Itoa(statusCode), r)
}

func (o *ResponsesObject) AddResponseCode(code string, r *Response) {
	if code == "" || r == nil {
		return
	}
	if o.Responses == nil {
		o.Responses = make(map[string]*Response)
	}
	o.Responses[code] = r
}

func NewResponse(desc string) *Response {
	resp := &Response{}
	resp.Description = desc
	return resp
}

type Response struct {
	Reference
	ResponseObject
	SpecExtensions
}

func (r Response) MarshalJSON() ([]byte, error) {
	return marshalReference(r.Reference, struct {
		ResponseObject
		Extensions map[string]any `json:",embed"`
	}{r.ResponseObject, r.SpecExtensions.Extensions})
}

func (r *Response) UnmarshalJSON(data []byte) error {
	var value struct {
		ResponseObject
		Extensions map[string]any `json:",embed"`
	}
	found, err := unmarshalReference(data, &r.Reference, &value)
	if err != nil || found {
		return err
	}
	r.ResponseObject = value.ResponseObject
	r.SpecExtensions.Extensions = filterExtensions(value.Extensions)
	return nil
}

type ResponseObject struct {
	Description string `json:"description"`
	WithHeaders
	WithContent
	WithLinks
}

type WithLinks struct {
	Links map[string]*Link `json:"links,omitzero"`
}

func (object *WithLinks) AddLink(name string, l *Link) {
	if l == nil {
		return
	}
	if object.Links == nil {
		object.Links = make(map[string]*Link)
	}
	object.Links[name] = l
}

func NewLink(operationId string) *Link {
	return &Link{
		OperationId: operationId,
	}
}

type Link struct {
	Reference
	LinkObject
	SpecExtensions
}

func (l Link) MarshalJSON() ([]byte, error) {
	return marshalReference(l.Reference, struct {
		LinkObject
		Extensions map[string]any `json:",embed"`
	}{l.LinkObject, l.SpecExtensions.Extensions})
}

func (l *Link) UnmarshalJSON(data []byte) error {
	var value struct {
		LinkObject
		Extensions map[string]any `json:",embed"`
	}
	found, err := unmarshalReference(data, &l.Reference, &value)
	if err != nil || found {
		return err
	}
	l.LinkObject = value.LinkObject
	l.SpecExtensions.Extensions = filterExtensions(value.Extensions)
	return nil
}

type LinkObject struct {
	OperationRef string                       `json:"operationRef,omitzero"`
	OperationId  string                       `json:"operationId,omitzero"`
	Parameters   map[string]RuntimeExpression `json:"parameters,omitzero"`
	RequestBody  RuntimeExpression            `json:"requestBody,omitzero"`
	Description  string                       `json:"description,omitzero"`
	Server       null.Value[Server]           `json:"server,omitzero"`
}

func (o *LinkObject) AddParameter(name string, expr RuntimeExpression) {
	if o.Parameters == nil {
		o.Parameters = make(map[string]RuntimeExpression)
	}
	o.Parameters[name] = expr
}

func (o *LinkObject) SetRequestBody(expr RuntimeExpression) {
	o.RequestBody = expr
}

type RuntimeExpression string
