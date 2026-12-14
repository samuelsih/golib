package oaspec

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"maps"
)

type Paths struct {
	Paths map[string]*PathItem
	SpecExtensions
}

func (p *Paths) AddPathItem(path string, item *PathItem) {
	if item == nil {
		return
	}
	if p.Paths == nil {
		p.Paths = make(map[string]*PathItem)
	}
	p.Paths[path] = item
}

func (p *Paths) AddOperation(method HttpMethod, path string, op *Operation) {
	if p.Paths == nil {
		p.Paths = make(map[string]*PathItem)
	}
	if p.Paths[path] == nil {
		p.Paths[path] = &PathItem{}
	}
	p.Paths[path].AddOperation(method, op)
}

func (p Paths) MarshalJSON() ([]byte, error) {
	members := make(map[string]any, len(p.Paths)+len(p.SpecExtensions.Extensions))
	for key, value := range p.Paths {
		members[key] = value
	}
	maps.Copy(members, p.SpecExtensions.Extensions)
	return json.Marshal(members, json.Deterministic(true))
}

func (p *Paths) UnmarshalJSON(data []byte) error {
	var members map[string]jsontext.Value
	if err := json.Unmarshal(data, &members); err != nil {
		return err
	}

	p.Paths = nil
	p.SpecExtensions.Extensions = nil
	for key, raw := range members {
		if isExtension(key) {
			var value any
			if err := json.Unmarshal(raw, &value); err != nil {
				return err
			}
			p.AddExtension(key, value)
			continue
		}

		var item *PathItem
		if err := json.Unmarshal(raw, &item); err != nil {
			return err
		}
		if p.Paths == nil {
			p.Paths = make(map[string]*PathItem)
		}
		p.Paths[key] = item
	}
	return nil
}

type PathItem struct {
	Reference
	Operations
	PathItemObject
	SpecExtensions
}

func (i PathItem) MarshalJSON() ([]byte, error) {
	if i.Ref != "" {
		return json.Marshal(i.Reference)
	}
	members := make(map[string]any, len(i.Operations)+len(i.SpecExtensions.Extensions))
	for method, operation := range i.Operations {
		members[string(method)] = operation
	}
	maps.Copy(members, i.SpecExtensions.Extensions)
	return json.Marshal(struct {
		Members map[string]any `json:",embed"`
		PathItemObject
	}{members, i.PathItemObject}, json.Deterministic(true))
}

func (i *PathItem) UnmarshalJSON(data []byte) error {
	var probe struct {
		Ref string `json:"$ref"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return err
	}
	if probe.Ref != "" {
		var ref Reference
		if err := json.Unmarshal(data, &ref); err != nil {
			return err
		}
		*i = PathItem{Reference: ref}
		return nil
	}

	var value struct {
		PathItemObject
		Members map[string]jsontext.Value `json:",embed"`
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}

	i.Reference = Reference{}
	i.PathItemObject = value.PathItemObject
	i.Operations = nil
	i.SpecExtensions.Extensions = nil
	for key, raw := range value.Members {
		if isExtension(key) {
			var extension any
			if err := json.Unmarshal(raw, &extension); err != nil {
				return err
			}
			i.AddExtension(key, extension)
			continue
		}

		var operation *Operation
		if err := json.Unmarshal(raw, &operation); err != nil {
			return err
		}
		i.AddOperation(HttpMethod(key), operation)
	}
	return nil
}

type HttpMethod string

const (
	GET     HttpMethod = "get"
	PUT     HttpMethod = "put"
	POST    HttpMethod = "post"
	DELETE  HttpMethod = "delete"
	OPTIONS HttpMethod = "options"
	HEAD    HttpMethod = "head"
	PATCH   HttpMethod = "patch"
	TRACE   HttpMethod = "trace"
)

type Operations map[HttpMethod]*Operation

func (v *Operations) AddOperation(method HttpMethod, op *Operation) {
	if v == nil || op == nil {
		return
	}
	if *v == nil {
		*v = make(Operations)
	}
	(*v)[method] = op
}

type PathItemObject struct {
	Summary     string `json:"summary,omitzero"`
	Description string `json:"description,omitzero"`

	Servers    []*Server    `json:"servers,omitzero"`
	Parameters []*Parameter `json:"parameters,omitzero"`
}
