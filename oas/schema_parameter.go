package oas

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/guregu/null/v6"
	"github.com/samuelsih/golib/oaspec"
	"github.com/samuelsih/golib/slicex"
)

// ParameterSchema is a fluent parameter definition.
type ParameterSchema[T any] struct {
	*schemaBase[T, *ParameterSchema[T]]
	param *oaspec.Parameter
}

func (p *ParameterSchema[T]) Schema(value *oaspec.Schema) *ParameterSchema[T] {
	if value != nil {
		*p.schema = *value
	}
	p.param.SetSchema(p.schema)
	return p
}

func (p *ParameterSchema[T]) Description(value string) *ParameterSchema[T] {
	p.param.Description = value
	return p
}

func (p *ParameterSchema[T]) Required() *ParameterSchema[T] {
	p.param.Required = true
	return p
}

func (p *ParameterSchema[T]) Deprecated() *ParameterSchema[T] {
	p.param.Deprecated = true
	p.schema.Deprecated = true
	return p
}

func (p *ParameterSchema[T]) Example(value T) *ParameterSchema[T] {
	p.param.Example = value
	return p
}

func (p *ParameterSchema[T]) NamedExample(name string, value T) *ParameterSchema[T] {
	if name == "" {
		name = nextExampleName(p.param.Examples)
	}
	p.param.AddExample(name, &oaspec.Example{Value: value})
	return p
}

func (p *ParameterSchema[T]) Examples(values ...T) *ParameterSchema[T] {
	for _, value := range values {
		p.param.AddExample(nextExampleName(p.param.Examples), &oaspec.Example{Value: value})
	}
	return p
}

func (p *ParameterSchema[T]) Extensions(value map[string]any) *ParameterSchema[T] {
	for key, item := range value {
		p.param.AddExtension(key, item)
	}
	return p
}

func (p *ParameterSchema[T]) Style(value oaspec.ParameterStyle) *ParameterSchema[T] {
	p.param.Style = value
	return p
}

func (p *ParameterSchema[T]) Explode(value bool) *ParameterSchema[T] {
	p.param.Explode = value
	return p
}

func (p *ParameterSchema[T]) AllowReserved(value bool) *ParameterSchema[T] {
	p.param.AllowReserved = value
	return p
}

func (p *ParameterSchema[T]) AllowEmptyValue(value bool) *ParameterSchema[T] {
	p.param.AllowEmptyValue = value
	return p
}

func (p *ParameterSchema[T]) Content(value map[string]*oaspec.MediaType) *ParameterSchema[T] {
	for mediaType, content := range value {
		p.param.AddContent(mediaType, content)
	}
	return p
}

// Path registers a path parameter by its path tag value.
func (r *ReqSchema) Path(name string) *ParameterSchema[any] {
	return r.parameterByName(pathParameterKind, name)
}

// PathFor registers a path parameter by its Go field pointer.
func (r *ReqSchema) PathFor[T any](field *T) *ParameterSchema[T] {
	return parameterFor[T](r, field, pathParameterKind)
}

// QueryParam registers a query parameter by its query tag value.
func (r *ReqSchema) QueryParam(name string) *ParameterSchema[any] {
	return r.parameterByName(queryParameterKind, name)
}

// QueryParamFor registers a query parameter by its Go field pointer.
func (r *ReqSchema) QueryParamFor[T any](field *T) *ParameterSchema[T] {
	return parameterFor[T](r, field, queryParameterKind)
}

// Header registers a header parameter by its header tag value.
func (r *ReqSchema) Header(name string) *ParameterSchema[any] {
	return r.parameterByName(headerParameterKind, name)
}

// HeaderFor registers a header parameter by its Go field pointer.
func (r *ReqSchema) HeaderFor[T any](field *T) *ParameterSchema[T] {
	return parameterFor[T](r, field, headerParameterKind)
}

// Cookie registers a cookie parameter by its cookie tag value.
func (r *ReqSchema) Cookie(name string) *ParameterSchema[any] {
	return r.parameterByName(cookieParameterKind, name)
}

// CookieFor registers a cookie parameter by its Go field pointer.
func (r *ReqSchema) CookieFor[T any](field *T) *ParameterSchema[T] {
	return parameterFor[T](r, field, cookieParameterKind)
}

// ParameterComponents returns the reusable parameter definitions.
func (r ReqSchema) ParameterComponents() map[string]*oaspec.Parameter {
	if r.def == nil {
		return make(map[string]*oaspec.Parameter)
	}
	return r.def.params.components()
}

// ParameterReferences returns sorted references to the registered parameters.
func (r ReqSchema) ParameterReferences() []*oaspec.Parameter {
	if r.def == nil {
		return nil
	}
	return r.def.params.references()
}

// parameterKind identifies one OpenAPI parameter location and its Go tag.
type parameterKind struct {
	position oaspec.Position
	tag      string
}

var (
	pathParameterKind   = parameterKind{position: oaspec.PositionPath, tag: "path"}
	queryParameterKind  = parameterKind{position: oaspec.PositionQuery, tag: "query"}
	headerParameterKind = parameterKind{position: oaspec.PositionHeader, tag: "header"}
	cookieParameterKind = parameterKind{position: oaspec.PositionCookie, tag: "cookie"}
)

func (k parameterKind) key(name string) string {
	return string(k.position) + "." + name
}

func (k parameterKind) newParameter(name string, schema *oaspec.Schema) *oaspec.Parameter {
	switch k.position {
	case oaspec.PositionPath:
		return oaspec.PathParameter(name, schema)
	case oaspec.PositionQuery:
		return oaspec.QueryParameter(name, schema, false)
	case oaspec.PositionHeader:
		return oaspec.HeaderParameter(name, schema, false)
	case oaspec.PositionCookie:
		return oaspec.CookieParameter(name, schema, false)
	default:
		return oaspec.QueryParameter(name, schema, false)
	}
}

type parameterDefinition struct {
	parameter *oaspec.Parameter
	schema    *oaspec.Schema
}

func (d *parameterDefinition) component() *oaspec.Parameter {
	if len(d.parameter.Content) == 0 {
		d.parameter.Schema = null.ValueFromPtr(d.schema)
	}
	return d.parameter
}

type parameterRegistry struct {
	entries map[string]*parameterDefinition
}

func newParameterRegistry() parameterRegistry {
	return parameterRegistry{entries: make(map[string]*parameterDefinition)}
}

func (r *parameterRegistry) add(kind parameterKind, name string, typ reflect.Type) *parameterDefinition {
	if r.entries == nil {
		r.entries = make(map[string]*parameterDefinition)
	}
	key := kind.key(name)
	if existing := r.entries[key]; existing != nil {
		return existing
	}

	schema := schemaForType(typ)
	definition := &parameterDefinition{
		parameter: kind.newParameter(name, schema),
		schema:    schema,
	}
	r.entries[key] = definition
	return definition
}

func (r parameterRegistry) components() map[string]*oaspec.Parameter {
	components := make(map[string]*oaspec.Parameter)
	for key, definition := range r.entries {
		components[key] = definition.component()
	}
	return components
}

func (r parameterRegistry) references() []*oaspec.Parameter {
	hasParams := len(r.entries) > 0
	if !hasParams {
		return nil
	}

	keys := make([]string, 0, len(r.entries))
	for key := range r.entries {
		keys = append(keys, key)
	}
	slices.Sort(keys)

	return slicex.Transform(keys, func(key string) *oaspec.Parameter {
		return &oaspec.Parameter{Ref: "#/components/parameters/" + key}
	})
}

func newParameterSchema[T any](definition *parameterDefinition) *ParameterSchema[T] {
	parameter := &ParameterSchema[T]{param: definition.parameter}
	parameter.schemaBase = newSchemaBase[T, *ParameterSchema[T]](definition.schema, parameter)
	return parameter
}

func inertParameter[T any]() *ParameterSchema[T] {
	parameter := &ParameterSchema[T]{param: &oaspec.Parameter{}}
	parameter.schemaBase = newSchemaBase[T, *ParameterSchema[T]](&oaspec.Schema{}, parameter)
	return parameter
}

func (r *ReqSchema) parameterByName(kind parameterKind, name string) *ParameterSchema[any] {
	hasType := r != nil && r.def != nil && r.def.ctx.typ != nil
	if !hasType {
		return inertParameter[any]()
	}

	binding, ok := r.def.ctx.findTagged(kind.tag, func(raw string) bool {
		return raw == name
	})
	if !ok {
		r.setErr(fmt.Errorf("oas: field with %s:%q not found", kind.tag, name))
		return inertParameter[any]()
	}

	definition := r.def.params.add(kind, name, binding.field.Type)
	return newParameterSchema[any](definition)
}

func parameterFor[T any](r *ReqSchema, field *T, kind parameterKind) *ParameterSchema[T] {
	hasType := r != nil && r.def != nil && r.def.ctx.typ != nil
	if !hasType {
		return inertParameter[T]()
	}
	if field == nil {
		r.setErr(fmt.Errorf("oas: %s field pointer is nil", kind.tag))
		return inertParameter[T]()
	}

	path, ok := r.def.ctx.pathByPointer(reflect.ValueOf(field).Pointer())
	if !ok {
		r.setErr(fmt.Errorf("oas: %s field pointer does not belong to %s", kind.tag, r.def.ctx.typ))
		return inertParameter[T]()
	}

	name, ok := path.taggedName(kind.tag)
	if !ok {
		last := path.last().field
		r.setErr(fmt.Errorf("oas: field %s has no %s tag", last.Name, kind.tag))
		return inertParameter[T]()
	}

	last := path.last().field
	definition := r.def.params.add(kind, name, last.Type)
	return newParameterSchema[T](definition)
}
