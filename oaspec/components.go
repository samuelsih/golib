package oaspec

import (
	"encoding/json/v2"
	"fmt"
	"strings"
)

type Components struct {
	ComponentsObject
	SpecExtensions
}

type ComponentsObject struct {
	Schemas    map[string]*Schema    `json:"schemas,omitzero"`
	Responses  map[string]*Response  `json:"responses,omitzero"`
	Parameters map[string]*Parameter `json:"parameters,omitzero"`
	WithExamples
	RequestBodies map[string]*RequestBody `json:"requestBodies,omitzero"`
	WithHeaders
	WithSecuritySchemes
	WithLinks
	WithCallbacks
	PathItems map[string]*PathItem `json:"pathItems,omitzero"`
}

func (object *ComponentsObject) AddSchema(id string, s *Schema) {
	if s == nil {
		return
	}
	if object.Schemas == nil {
		object.Schemas = make(map[string]*Schema)
	}
	object.Schemas[id] = s
}

func (object *ComponentsObject) AddResponse(id string, r *Response) {
	if r == nil {
		return
	}
	if object.Responses == nil {
		object.Responses = make(map[string]*Response)
	}
	object.Responses[id] = r
}

func (object *ComponentsObject) AddParameter(id string, p *Parameter) {
	if p == nil {
		return
	}
	if object.Parameters == nil {
		object.Parameters = make(map[string]*Parameter)
	}
	object.Parameters[id] = p
}

func (object *ComponentsObject) AddRequestBody(id string, e *RequestBody) {
	if e == nil {
		return
	}
	if object.RequestBodies == nil {
		object.RequestBodies = make(map[string]*RequestBody)
	}
	object.RequestBodies[id] = e
}

func (object *ComponentsObject) AddPathItem(id string, item *PathItem) {
	if item == nil {
		return
	}
	if object.PathItems == nil {
		object.PathItems = make(map[string]*PathItem)
	}
	object.PathItems[id] = item
}

func (object *ComponentsObject) RefSchema(id string) *Schema {
	if object.Schemas == nil || object.Schemas[id] == nil {
		return nil
	}
	return RefSchemaByRefer(NewComponentRefer("schemas", id))
}

func (object *ComponentsObject) RefResponse(id string) *Response {
	if object.Responses == nil || object.Responses[id] == nil {
		return nil
	}
	s := &Response{}
	s.Ref = NewComponentRefer("responses", id).RefString()
	return s
}

func (object *ComponentsObject) RefParameter(id string) *Parameter {
	if object.Parameters == nil || object.Parameters[id] == nil {
		return nil
	}
	s := &Parameter{}
	s.Ref = NewComponentRefer("parameters", id).RefString()
	return s
}

func (object *ComponentsObject) RefExample(id string) *Example {
	if object.Examples == nil || object.Examples[id] == nil {
		return nil
	}
	s := &Example{}
	s.Ref = NewComponentRefer("examples", id).RefString()
	return s
}

func (object *ComponentsObject) RefRequestBody(id string) *RequestBody {
	if object.RequestBodies == nil || object.RequestBodies[id] == nil {
		return nil
	}
	s := &RequestBody{}
	s.Ref = NewComponentRefer("requestBodies", id).RefString()
	return s
}

func (object *ComponentsObject) RefHeader(id string) *Header {
	if object.Headers == nil || object.Headers[id] == nil {
		return nil
	}
	s := &Header{}
	s.Ref = NewComponentRefer("headers", id).RefString()
	return s
}

func (object *ComponentsObject) RefLink(id string) *Link {
	if object.Links == nil || object.Links[id] == nil {
		return nil
	}
	s := &Link{}
	s.Ref = NewComponentRefer("links", id).RefString()
	return s
}

func (object *ComponentsObject) RefCallback(id string) *Callback {
	if object.Callbacks == nil || object.Callbacks[id] == nil {
		return nil
	}
	s := &Callback{}
	s.Ref = NewComponentRefer("callbacks", id).RefString()
	return s
}

func (object *ComponentsObject) RefPathItem(id string) *PathItem {
	if object.PathItems == nil || object.PathItems[id] == nil {
		return nil
	}
	return &PathItem{Ref: NewComponentRefer("pathItems", id).RefString()}
}

func (object *ComponentsObject) RequireSecurity(id string, scopes ...string) SecurityRequirement {
	if object.SecuritySchemes == nil || object.SecuritySchemes[id] == nil {
		return nil
	}
	ss := object.SecuritySchemes[id]
	if ss.Type == SecurityTypeOAuth2 {
		return SecurityRequirement{
			id: scopes,
		}
	}
	return SecurityRequirement{
		id: []string{},
	}
}

type Reference struct {
	Ref            string
	RefSummary     string
	RefDescription string
}

func (r Reference) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Ref         string `json:"$ref,omitzero"`
		Summary     string `json:"summary,omitzero"`
		Description string `json:"description,omitzero"`
	}{
		Ref:         r.Ref,
		Summary:     r.RefSummary,
		Description: r.RefDescription,
	})
}

func (r *Reference) UnmarshalJSON(data []byte) error {
	var value struct {
		Ref         string `json:"$ref"`
		Summary     string `json:"summary"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	r.Ref = value.Ref
	r.RefSummary = value.Summary
	r.RefDescription = value.Description
	return nil
}

type Refer interface {
	RefString() string
}

func marshalReference(ref Reference, value any) ([]byte, error) {
	if ref.Ref != "" {
		return json.Marshal(ref)
	}
	return json.Marshal(value, json.Deterministic(true))
}

func unmarshalReference(data []byte, ref *Reference, value any) (bool, error) {
	var probe struct {
		Ref string `json:"$ref"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return false, err
	}
	if probe.Ref != "" {
		if err := json.Unmarshal(data, ref); err != nil {
			return false, err
		}
		return true, nil
	}
	*ref = Reference{}
	return false, json.Unmarshal(data, value)
}

func NewComponentRefer(group string, id string) *ComponentRefer {
	return &ComponentRefer{
		Group: group,
		ID:    id,
	}
}

func ParseComponentRefer(ref string) *ComponentRefer {
	if strings.HasPrefix(ref, "#/components") {
		parts := strings.Split(ref, "/")
		if len(parts) == 4 {
			return &ComponentRefer{
				Group: parts[2],
				ID:    parts[3],
			}
		}
	}
	return nil
}

type ComponentRefer struct {
	Group string
	ID    string
}

func (ref ComponentRefer) RefString() string {
	return fmt.Sprintf("#/components/%s/%s", ref.Group, ref.ID)
}

type StringRefer struct {
	Ref string `json:"$ref,omitzero"`
}

func (ref StringRefer) RefString() string {
	return ref.Ref
}
