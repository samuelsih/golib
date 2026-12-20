package websrv

import (
	"fmt"
	"net/http"
	"reflect"

	"github.com/samuelsih/golib/oaspec"
	"github.com/samuelsih/golib/reflectx"
)

// ResponseDefiner is implemented by response payload types or response wrapper
// types to refine their OpenAPI schema. Use a pointer receiver for field
// pointer resolution in HeaderFor and CookieFor.
type ResponseDefiner interface {
	DefineRespSchema(s *RespSchema)
}

// RespSchema collects OpenAPI response definitions. Build it with NewRespSchema
// or let the router derive it from a handler response type.
type RespSchema struct {
	def *responseDefinition
}

// NewRespSchema builds a response schema and calls definer when it is not nil.
func NewRespSchema(definer ResponseDefiner) *RespSchema {
	schema := newRespSchema()
	schema.def.schemas = newResponseSchemaRegistry(nil)
	if definer == nil {
		return schema
	}

	value := reflect.ValueOf(definer)
	typ := value.Type()
	if typ.Kind() == reflect.Pointer {
		elemType := typ.Elem()
		if value.IsNil() {
			ptr := reflect.New(elemType)
			resolved, ok := reflect.TypeAssert[ResponseDefiner](ptr)
			if !ok {
				return schema
			}
			schema.def.wrapper = structContext{typ: elemType, base: ptr.Elem()}
			schema.applyInstance(ptr.Interface())
			resolved.DefineRespSchema(schema)
			return schema
		}

		schema.def.wrapper = structContext{typ: elemType}
		if elemType.Kind() == reflect.Struct {
			schema.def.wrapper.base = value.Elem()
		}
		schema.applyInstance(definer)
		definer.DefineRespSchema(schema)
		return schema
	}

	if typ.Kind() == reflect.Struct {
		schema.def.wrapper.typ = typ
	}
	schema.applyInstance(definer)
	definer.DefineRespSchema(schema)
	return schema
}

// Err returns the first response definition error.
func (r *RespSchema) Err() error {
	return r.def.err
}

// Description sets the response description.
func (r *RespSchema) Description(value string) *RespSchema {
	r.def.description = value
	return r
}

// Body returns the object schema builder for the current payload type.
func (r *RespSchema) Body() *ObjectSchema {
	node := r.def.currentNode
	if node == nil {
		node = r.def.bodyNode
	}
	if node == nil || node.ctx.typ == nil || indirectType(node.ctx.typ).Kind() != reflect.Struct {
		r.setErr(fmt.Errorf("websrv: response has no object body schema"))
		return &ObjectSchema{}
	}
	return &ObjectSchema{node: node}
}

// Content returns a builder for the given response media type.
func (r *RespSchema) Content(mediaType string) *ContentSchema {
	if mediaType == "" {
		r.setErr(fmt.Errorf("websrv: response content media type is empty"))
		return &ContentSchema{mediaType: &oaspec.MediaType{}}
	}
	return &ContentSchema{mediaType: r.def.content.mediaType(mediaType)}
}

// Header registers or returns a response header definition by its HTTP name.
func (r *RespSchema) Header(name string) *HeaderSchema[any] {
	if name == "" {
		r.setErr(fmt.Errorf("websrv: response header name is empty"))
		return inertHeader[any]()
	}
	entry := r.def.headers.ensure(name, nil, false)
	return newHeaderSchema[any](entry)
}

// HeaderFor registers or returns a response header definition from a response
// struct field pointer. The header name comes from the field's header tag.
func (r *RespSchema) HeaderFor[T any](field *T) *HeaderSchema[T] {
	if field == nil {
		r.setErr(fmt.Errorf("websrv: response header field pointer is nil"))
		return inertHeader[T]()
	}

	path, ok := r.def.pointerPath(field, "header")
	if !ok {
		return inertHeader[T]()
	}

	name, ok := path.taggedName("header")
	if !ok {
		last := path.last().field
		r.setErr(fmt.Errorf("websrv: field %s has no header tag", last.Name))
		return inertHeader[T]()
	}

	last := path.last().field
	entry := r.def.headers.ensure(name, last.Type, headerFieldRequired(last.Type))
	return newHeaderSchema[T](entry)
}

// Cookie registers or returns a response cookie definition by name.
func (r *RespSchema) Cookie(name string) *CookieSchema {
	if name == "" {
		r.setErr(fmt.Errorf("websrv: response cookie name is empty"))
		return &CookieSchema{}
	}
	definition := r.def.cookies.ensure(name, &r.def.headers)
	return &CookieSchema{response: r, cookie: definition}
}

// CookieFor registers or returns a response cookie definition from a response
// struct field pointer.
func (r *RespSchema) CookieFor(field any) *CookieSchema {
	if field == nil {
		r.setErr(fmt.Errorf("websrv: response cookie field pointer is nil"))
		return &CookieSchema{}
	}
	value := reflect.ValueOf(field)
	if value.Kind() != reflect.Pointer {
		r.setErr(fmt.Errorf("websrv: response cookie field must be a pointer"))
		return &CookieSchema{}
	}

	path, ok := r.def.pointerPath(field, "cookie")
	if !ok {
		return &CookieSchema{}
	}

	last := path.last().field
	name, _ := reflectx.GetTagValueAs[string](last, "cookie")
	if name == "" {
		name = last.Name
	}
	definition := r.def.cookies.ensure(name, &r.def.headers)
	return &CookieSchema{response: r, cookie: definition}
}

// ToResponse builds the OpenAPI response.
func (r *RespSchema) ToResponse() *oaspec.Response {
	return r.def.toResponse()
}

type responseDefinition struct {
	description string
	headers     responseHeaderSet
	content     responseContentSet
	cookies     responseCookieSet
	err         error
	errSink     func(error)
	bodyNode    *schemaNode
	currentNode *schemaNode
	wrapper     structContext
	schemas     *responseSchemaRegistry
}

func newRespSchema() *RespSchema {
	return &RespSchema{def: newResponseDefinition()}
}

func newResponseDefinition() *responseDefinition {
	return &responseDefinition{
		headers: newResponseHeaderSet(),
		content: newResponseContentSet(),
		cookies: newResponseCookieSet(),
	}
}

func (r *RespSchema) applyInstance(instance any) {
	if provider, ok := instance.(responseSchemaProvider); ok {
		provider.applyResponseSchema(r)
	}
	r.def.scanWrapperFields()
}

func (r *RespSchema) setErr(err error) {
	r.def.setErr(err)
}

func (d *responseDefinition) setErr(err error) {
	if err == nil {
		return
	}
	if d.errSink != nil {
		d.errSink(err)
		return
	}
	if d.err == nil {
		d.err = err
	}
}

func (d *responseDefinition) toResponse() *oaspec.Response {
	d.cookies.finalize(&d.headers)

	description := d.description
	if description == "" {
		description = http.StatusText(http.StatusOK)
	}
	response := oaspec.NewResponse(description)

	if headers := d.headers.toMap(); len(headers) > 0 {
		response.Headers = headers
	}
	if content := d.content.toMap(); len(content) > 0 {
		response.Content = content
	}
	return response
}

func (d *responseDefinition) pointerPath(field any, tag string) (fieldPath, bool) {
	wrapper := d.wrapper
	if wrapper.typ == nil || wrapper.typ.Kind() != reflect.Struct || !wrapper.base.IsValid() {
		d.setErr(fmt.Errorf("websrv: response %s field pointer has no struct context", tag))
		return nil, false
	}

	path, ok := wrapper.pathByPointer(reflect.ValueOf(field).Pointer())
	if !ok {
		d.setErr(fmt.Errorf("websrv: response %s field pointer does not belong to %s", tag, wrapper.typ))
		return nil, false
	}
	return path, true
}

func (d *responseDefinition) scanWrapperFields() {
	typ := d.wrapper.typ
	if typ == nil || typ.Kind() != reflect.Struct {
		return
	}

	for field := range typ.Fields() {
		unexported := field.PkgPath != "" && !field.Anonymous
		if unexported {
			continue
		}

		if name, ok := reflectx.GetTagValueAs[string](field, "header"); ok && name != "" {
			d.headers.ensure(name, field.Type, headerFieldRequired(field.Type))
		}

		if cookieName, ok := reflectx.GetTagValueAs[string](field, "cookie"); ok && cookieName != "" {
			d.cookies.ensure(cookieName, &d.headers)
		} else if isHTTPCookieType(field.Type) {
			d.cookies.ensure(field.Name, &d.headers)
		}
	}
}
