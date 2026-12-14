package oas

import (
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"

	"github.com/guregu/null/v6"
	"github.com/samuelsih/golib/oaspec"
	"github.com/samuelsih/golib/reflectx"
)

// ResponseDefiner is implemented by response payload types or response wrapper
// types to refine their OpenAPI schema. Use a pointer receiver for field
// pointer resolution in HeaderFor and CookieFor.
type ResponseDefiner interface {
	DefineRespSchema(s *RespSchema)
}

// responseSchemaProvider is implemented by built-in responders to supply their
// base content type and schema.
type responseSchemaProvider interface {
	applyResponseSchema(s *RespSchema)
}

func (JSONResp[T]) applyResponseSchema(s *RespSchema) {
	s.setJSONBody(reflect.TypeFor[T]())
}

func (ByteResp) applyResponseSchema(s *RespSchema) {
	s.setContent("application/octet-stream", oaspec.Binary())
}

func (StringResp) applyResponseSchema(s *RespSchema) {
	s.setContent("text/plain", schemaForType(reflect.TypeFor[StringResp]()))
}

func (HTMLResp) applyResponseSchema(s *RespSchema) {
	s.setContent("text/html", schemaForType(reflect.TypeFor[HTMLResp]()))
}

func (SSEResp) applyResponseSchema(s *RespSchema) {
	s.setContent("text/event-stream", oaspec.String())
}

func (OctetStreamResp) applyResponseSchema(s *RespSchema) {
	s.setContent("application/octet-stream", oaspec.Binary())
}

func (NoopResp) applyResponseSchema(*RespSchema) {}

// RespSchema collects OpenAPI response definitions. Build it with NewRespSchema
// or let the router derive it from a handler response type.
type RespSchema struct {
	state *respSchemaState
}

type respSchemaState struct {
	description string
	headers     map[string]*headerEntry
	content     map[string]*oaspec.MediaType
	cookies     map[string]*cookieDef
	err         error
	errSink     func(error)
	bodyNode    *schemaNode
	currentNode *schemaNode
	wrapperType reflect.Type
	wrapperBase reflect.Value
	router      *Router
}

type headerEntry struct {
	name   string
	header *oaspec.Header
	schema *oaspec.Schema
}

type cookieDef struct {
	name        string
	description string
}

func newRespSchemaState() *respSchemaState {
	return &respSchemaState{
		headers: make(map[string]*headerEntry),
		content: make(map[string]*oaspec.MediaType),
		cookies: make(map[string]*cookieDef),
	}
}

// NewRespSchema builds a response schema and calls definer when it is not nil.
func NewRespSchema(definer ResponseDefiner) *RespSchema {
	state := newRespSchemaState()
	state.router = &Router{
		oapi:        oaspec.NewOpenAPI(),
		schemaNames: make(map[reflect.Type]string),
	}
	schema := &RespSchema{state: state}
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
			schema.state.wrapperType = elemType
			schema.state.wrapperBase = ptr.Elem()
			schema.applyInstance(ptr.Interface())
			resolved.DefineRespSchema(schema)
			return schema
		}

		schema.state.wrapperType = elemType
		if elemType.Kind() == reflect.Struct {
			schema.state.wrapperBase = value.Elem()
		}
		schema.applyInstance(definer)
		definer.DefineRespSchema(schema)
		return schema
	}

	if typ.Kind() == reflect.Struct {
		schema.state.wrapperType = typ
	}
	schema.applyInstance(definer)
	definer.DefineRespSchema(schema)
	return schema
}

func (r *RespSchema) applyInstance(instance any) {
	if provider, ok := instance.(responseSchemaProvider); ok {
		provider.applyResponseSchema(r)
	}
	r.scanWrapperHeadersAndCookies()
}

// Err returns the first response definition error.
func (r *RespSchema) Err() error {
	if r == nil || r.state == nil {
		return nil
	}
	return r.state.err
}

func (r *RespSchema) setErr(err error) {
	if r == nil || r.state == nil {
		return
	}
	r.state.setErr(err)
}

func (s *respSchemaState) setErr(err error) {
	if err == nil {
		return
	}
	if s.errSink != nil {
		s.errSink(err)
		return
	}
	if s.err == nil {
		s.err = err
	}
}

// Description sets the response description.
func (r *RespSchema) Description(value string) *RespSchema {
	if r == nil || r.state == nil {
		return r
	}
	r.state.description = value
	return r
}

// Body returns the object schema builder for the current payload type.
func (r *RespSchema) Body() *ObjectSchema {
	if r == nil || r.state == nil {
		return &ObjectSchema{}
	}

	node := r.state.currentNode
	if node == nil {
		node = r.state.bodyNode
	}
	if node == nil || node.typ == nil || indirectType(node.typ).Kind() != reflect.Struct {
		r.setErr(fmt.Errorf("oas: response has no object body schema"))
		return &ObjectSchema{}
	}
	return &ObjectSchema{node: node}
}

// Content returns a builder for the given response media type.
func (r *RespSchema) Content(mediaType string) *ContentSchema {
	if r == nil || r.state == nil {
		return &ContentSchema{}
	}
	if mediaType == "" {
		r.setErr(fmt.Errorf("oas: response content media type is empty"))
		return &ContentSchema{}
	}
	mt := r.state.content[mediaType]
	if mt == nil {
		mt = &oaspec.MediaType{}
		r.state.content[mediaType] = mt
	}
	return &ContentSchema{state: r.state, mediaType: mt}
}

// Header registers or returns a response header definition by its HTTP name.
func (r *RespSchema) Header(name string) *HeaderSchema[any] {
	if r == nil || r.state == nil {
		return inertHeader[any]()
	}
	if name == "" {
		r.setErr(fmt.Errorf("oas: response header name is empty"))
		return inertHeader[any]()
	}
	entry := r.state.ensureHeader(name, nil, false)
	return newHeaderSchema[any](entry)
}

// HeaderFor registers or returns a response header definition from a response
// struct field pointer. The header name comes from the field's header tag.
func (r *RespSchema) HeaderFor[T any](field *T) *HeaderSchema[T] {
	if r == nil || r.state == nil {
		return inertHeader[T]()
	}
	if field == nil {
		r.setErr(fmt.Errorf("oas: response header field pointer is nil"))
		return inertHeader[T]()
	}
	path, ok := r.fieldPath(field, "header")
	if !ok {
		return inertHeader[T]()
	}
	last := path[len(path)-1]
	name, ok := reflectx.GetTagValueAs[string](last.field, "header")
	if !ok || name == "" {
		r.setErr(fmt.Errorf("oas: field %s has no header tag", last.field.Name))
		return inertHeader[T]()
	}
	entry := r.state.ensureHeader(name, last.field.Type, headerFieldRequired(last.field.Type))
	return newHeaderSchema[T](entry)
}

// Cookie registers or returns a response cookie definition by name.
func (r *RespSchema) Cookie(name string) *CookieSchema {
	if r == nil || r.state == nil {
		return &CookieSchema{}
	}
	if name == "" {
		r.setErr(fmt.Errorf("oas: response cookie name is empty"))
		return &CookieSchema{}
	}
	return &CookieSchema{state: r.state, def: r.state.ensureCookie(name)}
}

// CookieFor registers or returns a response cookie definition from a response
// struct field pointer.
func (r *RespSchema) CookieFor(field any) *CookieSchema {
	if r == nil || r.state == nil {
		return &CookieSchema{}
	}
	if field == nil {
		r.setErr(fmt.Errorf("oas: response cookie field pointer is nil"))
		return &CookieSchema{}
	}
	value := reflect.ValueOf(field)
	if value.Kind() != reflect.Pointer {
		r.setErr(fmt.Errorf("oas: response cookie field must be a pointer"))
		return &CookieSchema{}
	}
	path, ok := r.fieldPath(field, "cookie")
	if !ok {
		return &CookieSchema{}
	}
	last := path[len(path)-1]
	name, _ := reflectx.GetTagValueAs[string](last.field, "cookie")
	if name == "" {
		name = last.field.Name
	}
	return &CookieSchema{state: r.state, def: r.state.ensureCookie(name)}
}

func (r *RespSchema) fieldPath(field any, tag string) ([]resolvedField, bool) {
	state := r.state
	if state.wrapperType == nil || state.wrapperType.Kind() != reflect.Struct || !state.wrapperBase.IsValid() {
		r.setErr(fmt.Errorf("oas: response %s field pointer has no struct context", tag))
		return nil, false
	}
	path, ok := resolveFieldPath(state.wrapperBase, state.wrapperType, reflect.ValueOf(field).Pointer())
	if !ok {
		r.setErr(fmt.Errorf("oas: response %s field pointer does not belong to %s", tag, state.wrapperType))
		return nil, false
	}
	return path, true
}

func (s *respSchemaState) ensureHeader(name string, typ reflect.Type, required bool) *headerEntry {
	key := strings.ToLower(name)
	if entry := s.headers[key]; entry != nil {
		return entry
	}

	schema := &oaspec.Schema{}
	if typ != nil {
		schema = schemaForType(typ)
	}
	entry := &headerEntry{
		name:   name,
		header: &oaspec.Header{Required: required},
		schema: schema,
	}
	s.headers[key] = entry
	return entry
}

func (s *respSchemaState) ensureSetCookieHeader() *headerEntry {
	entry := s.ensureHeader("Set-Cookie", nil, false)
	if isZeroSchema(entry.schema) {
		*entry.schema = *schemaForType(reflect.TypeFor[string]())
	}
	return entry
}

func (s *respSchemaState) ensureCookie(name string) *cookieDef {
	s.ensureSetCookieHeader()
	if def := s.cookies[name]; def != nil {
		return def
	}
	def := &cookieDef{name: name}
	s.cookies[name] = def
	return def
}

func (s *respSchemaState) finalizeCookies() {
	if len(s.cookies) == 0 {
		return
	}
	entry := s.ensureSetCookieHeader()
	if entry.header.Description != "" {
		return
	}

	names := make([]string, 0, len(s.cookies))
	for name := range s.cookies {
		names = append(names, name)
	}
	slices.Sort(names)

	parts := make([]string, 0, len(names))
	for _, name := range names {
		def := s.cookies[name]
		if def.description == "" {
			parts = append(parts, name)
			continue
		}
		if len(names) == 1 {
			parts = append(parts, def.description)
			continue
		}
		parts = append(parts, name+": "+def.description)
	}
	entry.header.Description = strings.Join(parts, ", ")
}

// ToResponse builds the OpenAPI response.
func (r *RespSchema) ToResponse() *oaspec.Response {
	if r == nil || r.state == nil {
		return oaspec.NewResponse(http.StatusText(http.StatusOK))
	}
	r.state.finalizeCookies()

	description := r.state.description
	if description == "" {
		description = http.StatusText(http.StatusOK)
	}
	response := oaspec.NewResponse(description)

	if len(r.state.headers) > 0 {
		headers := make(map[string]*oaspec.Header, len(r.state.headers))
		for _, entry := range r.state.headers {
			if !isZeroSchema(entry.schema) {
				entry.header.SetSchema(entry.schema)
			}
			headers[entry.name] = entry.header
		}
		response.Headers = headers
	}
	if len(r.state.content) > 0 {
		response.Content = r.state.content
	}
	return response
}

func (r *RespSchema) setJSONBody(typ reflect.Type) {
	builder := &responseSchemaBuilder{
		router:   r.state.router,
		state:    r.state,
		building: make(map[reflect.Type]bool),
	}
	result := builder.buildType(typ)
	r.state.content["application/json"] = oaspec.NewMediaTypeWithSchema(result.schema)
	r.state.bodyNode = result.node
}

func (r *RespSchema) setContent(mediaType string, schema *oaspec.Schema) {
	if r == nil || r.state == nil {
		return
	}
	r.state.content[mediaType] = oaspec.NewMediaTypeWithSchema(schema)
}

func (r *RespSchema) scanWrapperHeadersAndCookies() {
	if r == nil || r.state == nil {
		return
	}
	typ := r.state.wrapperType
	if typ == nil || typ.Kind() != reflect.Struct {
		return
	}

	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		unexported := field.PkgPath != "" && !field.Anonymous
		if unexported {
			continue
		}

		if name, ok := reflectx.GetTagValueAs[string](field, "header"); ok && name != "" {
			r.state.ensureHeader(name, field.Type, headerFieldRequired(field.Type))
		}

		cookieName, hasCookieTag := reflectx.GetTagValueAs[string](field, "cookie")
		isCookie := isHTTPCookieType(field.Type)
		if isCookie || (hasCookieTag && cookieName != "") {
			if cookieName == "" {
				cookieName = field.Name
			}
			r.state.ensureCookie(cookieName)
		}
	}
}

// ContentSchema is a fluent builder for one response media type.
type ContentSchema struct {
	state     *respSchemaState
	mediaType *oaspec.MediaType
}

func (c *ContentSchema) Schema(value *oaspec.Schema) *ContentSchema {
	if c == nil || c.mediaType == nil {
		return c
	}
	c.mediaType.Schema = null.ValueFromPtr(value)
	return c
}

func (c *ContentSchema) Example(value any) *ContentSchema {
	if c == nil || c.mediaType == nil {
		return c
	}
	c.mediaType.Example = value
	return c
}

func (c *ContentSchema) NamedExample(name string, value any) *ContentSchema {
	if c == nil || c.mediaType == nil {
		return c
	}
	if name == "" {
		name = nextExampleName(c.mediaType.Examples)
	}
	c.mediaType.AddExample(name, &oaspec.Example{Value: value})
	return c
}

func (c *ContentSchema) Raw(value *oaspec.MediaType) *ContentSchema {
	if c == nil || c.mediaType == nil || value == nil {
		return c
	}
	*c.mediaType = *value
	return c
}

func (c *ContentSchema) Extensions(value map[string]any) *ContentSchema {
	if c == nil || c.mediaType == nil {
		return c
	}
	for key, item := range value {
		c.mediaType.AddExtension(key, item)
	}
	return c
}

// HeaderSchema is a fluent response header definition.
type HeaderSchema[T any] struct {
	*valueSchema[T]
	header *oaspec.Header
}

func inertHeader[T any]() *HeaderSchema[T] {
	header := &oaspec.Header{}
	return &HeaderSchema[T]{
		valueSchema: &valueSchema[T]{schema: &oaspec.Schema{}, header: header},
		header:      header,
	}
}

func newHeaderSchema[T any](entry *headerEntry) *HeaderSchema[T] {
	return &HeaderSchema[T]{
		valueSchema: &valueSchema[T]{schema: entry.schema, header: entry.header},
		header:      entry.header,
	}
}

func (h *HeaderSchema[T]) Description(value string) *HeaderSchema[T] {
	if h != nil && h.valueSchema != nil {
		h.valueSchema.Description(value)
	}
	return h
}

func (h *HeaderSchema[T]) Required() *HeaderSchema[T] {
	if h != nil && h.valueSchema != nil {
		h.valueSchema.Required()
	}
	return h
}

func (h *HeaderSchema[T]) Deprecated() *HeaderSchema[T] {
	if h != nil && h.valueSchema != nil {
		h.valueSchema.Deprecated()
	}
	return h
}

func (h *HeaderSchema[T]) Default(value T) *HeaderSchema[T] {
	if h != nil && h.valueSchema != nil {
		h.valueSchema.Default(value)
	}
	return h
}

func (h *HeaderSchema[T]) Example(value T) *HeaderSchema[T] {
	if h != nil && h.valueSchema != nil {
		h.valueSchema.Example(value)
	}
	return h
}

func (h *HeaderSchema[T]) NamedExample(name string, value T) *HeaderSchema[T] {
	if h != nil && h.valueSchema != nil {
		h.valueSchema.NamedExample(name, value)
	}
	return h
}

func (h *HeaderSchema[T]) Examples(values ...T) *HeaderSchema[T] {
	if h != nil && h.valueSchema != nil {
		h.valueSchema.Examples(values...)
	}
	return h
}

func (h *HeaderSchema[T]) Schema(value *oaspec.Schema) *HeaderSchema[T] {
	if h != nil && h.valueSchema != nil {
		h.valueSchema.Schema(value)
	}
	return h
}

func (h *HeaderSchema[T]) Extensions(value map[string]any) *HeaderSchema[T] {
	if h != nil && h.valueSchema != nil {
		h.valueSchema.Extensions(value)
	}
	return h
}

// CookieSchema is a fluent response cookie definition. Cookies map to the
// Set-Cookie response header.
type CookieSchema struct {
	state *respSchemaState
	def   *cookieDef
}

func (c *CookieSchema) Description(value string) *CookieSchema {
	if c != nil && c.def != nil {
		c.def.description = value
	}
	return c
}

func (c *CookieSchema) Example(value string) *CookieSchema {
	if c == nil || c.state == nil {
		return c
	}
	entry := c.state.ensureSetCookieHeader()
	entry.header.Example = value
	return c
}

func headerFieldRequired(t reflect.Type) bool {
	return t.Kind() != reflect.Pointer
}

func isHTTPCookieType(t reflect.Type) bool {
	return indirectType(t) == reflect.TypeFor[http.Cookie]()
}

type schemaBuildResult struct {
	schema *oaspec.Schema
	node   *schemaNode
}

type responseSchemaBuilder struct {
	router   *Router
	state    *respSchemaState
	building map[reflect.Type]bool
}

func (b *responseSchemaBuilder) buildType(t reflect.Type) schemaBuildResult {
	if t == nil {
		return schemaBuildResult{schema: &oaspec.Schema{}}
	}

	nullable := false
	base := t
	for {
		if base.Kind() == reflect.Pointer {
			nullable = true
			base = base.Elem()
			continue
		}
		if inner, ok := nullableBase(base); ok {
			nullable = true
			base = inner
			continue
		}
		break
	}

	result := b.buildNonNullable(base)
	if nullable {
		result.schema = withNullableSchema(result.schema)
	}
	return result
}

func (b *responseSchemaBuilder) buildNonNullable(t reflect.Type) schemaBuildResult {
	if t == timeType || t == durationType {
		return schemaBuildResult{schema: schemaForType(t)}
	}
	if t.Implements(textMarshalerType) || reflect.PointerTo(t).Implements(textMarshalerType) {
		return schemaBuildResult{schema: schemaForType(t)}
	}

	switch t.Kind() {
	case reflect.Slice, reflect.Array:
		if t.Elem().Kind() == reflect.Uint8 {
			return schemaBuildResult{schema: schemaForType(t)}
		}
		items := b.buildType(t.Elem())
		schema := &oaspec.Schema{
			Type:  oaspec.Types{oaspec.TypeArray},
			Items: items.schema,
		}
		return schemaBuildResult{schema: schema}

	case reflect.Map:
		values := b.buildType(t.Elem())
		schema := &oaspec.Schema{
			Type: oaspec.Types{oaspec.TypeObject},
			AdditionalProperties: &oaspec.SchemaOrBool{
				Allows: true,
				Schema: values.schema,
			},
		}
		return schemaBuildResult{schema: schema}

	case reflect.Struct:
		if t.Name() != "" && t.PkgPath() != "" {
			return b.buildNamedStruct(t)
		}
		schema := &oaspec.Schema{
			Type:       oaspec.Types{oaspec.TypeObject},
			Properties: make(map[string]*oaspec.Schema),
		}
		node := &schemaNode{
			errSink: b.state.setErr,
			schema:  schema,
			typ:     t,
			base:    reflect.New(t).Elem(),
		}
		b.fillStruct(node)
		return schemaBuildResult{schema: schema, node: node}

	default:
		return schemaBuildResult{schema: schemaForType(t)}
	}
}

func (b *responseSchemaBuilder) buildNamedStruct(t reflect.Type) schemaBuildResult {
	if b.building[t] && b.router != nil {
		if name, ok := b.router.schemaNames[t]; ok {
			return schemaBuildResult{schema: oaspec.RefSchema("#/components/schemas/" + name)}
		}
	}

	if b.router != nil && b.router.schemaNames != nil {
		if name, ok := b.router.schemaNames[t]; ok {
			schema := b.router.oapi.Components.Schemas[name]
			if schema == nil {
				schema = &oaspec.Schema{Type: oaspec.Types{oaspec.TypeObject}, Properties: make(map[string]*oaspec.Schema)}
				b.router.oapi.Components.AddSchema(name, schema)
			}
			node := &schemaNode{
				errSink: b.state.setErr,
				schema:  schema,
				typ:     t,
				base:    reflect.New(t).Elem(),
			}
			return schemaBuildResult{
				schema: oaspec.RefSchema("#/components/schemas/" + name),
				node:   node,
			}
		}
	}

	if b.router == nil {
		b.state.setErr(fmt.Errorf("oas: response schema builder has no router"))
		return schemaBuildResult{schema: &oaspec.Schema{}}
	}

	name := b.router.registerSchemaName(t)
	schema := &oaspec.Schema{
		Type:       oaspec.Types{oaspec.TypeObject},
		Properties: make(map[string]*oaspec.Schema),
	}
	b.router.oapi.Components.AddSchema(name, schema)

	basePtr := reflect.New(t)
	node := &schemaNode{
		errSink: b.state.setErr,
		schema:  schema,
		typ:     t,
		base:    basePtr.Elem(),
	}

	b.building[t] = true
	b.fillStruct(node)
	delete(b.building, t)

	if definer, ok := reflect.TypeAssert[ResponseDefiner](basePtr); ok {
		childState := newRespSchemaState()
		childState.errSink = b.state.setErr
		childState.bodyNode = node
		childState.currentNode = node
		definer.DefineRespSchema(&RespSchema{state: childState})
	}
	slices.Sort(node.schema.Required)

	return schemaBuildResult{
		schema: oaspec.RefSchema("#/components/schemas/" + name),
		node:   node,
	}
}

func (b *responseSchemaBuilder) fillStruct(node *schemaNode) {
	reflectx.WalkFields(node.typ, isFlattenedField, func(field reflect.StructField) {
		jsonField := reflectx.JSONFieldOf(field)
		if jsonField.Skip || jsonField.Name == "" {
			return
		}
		if _, exists := node.schema.Properties[jsonField.Name]; exists {
			return
		}

		result := b.buildType(field.Type)
		node.schema.Properties[jsonField.Name] = result.schema
		if !jsonField.Omit {
			node.schema.Required = appendUnique(node.schema.Required, jsonField.Name)
		}
	})
	slices.Sort(node.schema.Required)
}

func withNullableSchema(schema *oaspec.Schema) *oaspec.Schema {
	if schema == nil {
		return &oaspec.Schema{Type: oaspec.Types{oaspec.TypeNull}}
	}
	if schema.Ref != "" {
		ref := *schema
		return &oaspec.Schema{
			AnyOf: []*oaspec.Schema{
				&ref,
				{Type: oaspec.Types{oaspec.TypeNull}},
			},
		}
	}
	if len(schema.Type) == 0 {
		return schema
	}
	if !schema.Type.Has(oaspec.TypeNull) {
		schema.Type = append(schema.Type, oaspec.TypeNull)
	}
	return schema
}

func isZeroSchema(schema *oaspec.Schema) bool {
	if schema == nil {
		return true
	}
	return reflectx.IsEmptyValue(reflect.ValueOf(*schema))
}

func sanitizeSchemaName(name string) string {
	var out strings.Builder
	for _, char := range name {
		switch {
		case char >= 'a' && char <= 'z',
			char >= 'A' && char <= 'Z',
			char >= '0' && char <= '9',
			char == '_', char == '.', char == '-':
			out.WriteRune(char)
		default:
			out.WriteRune('_')
		}
	}
	return out.String()
}

func packageShortName(path string) string {
	index := strings.LastIndex(path, "/")
	if index < 0 {
		return path
	}
	return path[index+1:]
}

func (r *Router) registerSchemaName(t reflect.Type) string {
	if r.schemaNames == nil {
		r.schemaNames = make(map[reflect.Type]string)
	}
	if name, ok := r.schemaNames[t]; ok {
		return name
	}

	base := sanitizeSchemaName(t.Name())
	if base == "" {
		base = "Schema"
	}

	candidate := base
	if r.oapi.Components.Schemas[candidate] != nil {
		pkg := sanitizeSchemaName(packageShortName(t.PkgPath()))
		if pkg != "" {
			candidate = pkg + "_" + base
		}
		for index := 2; r.oapi.Components.Schemas[candidate] != nil; index++ {
			candidate = fmt.Sprintf("%s_%d", base, index)
		}
	}

	r.schemaNames[t] = candidate
	return candidate
}

func (r *Router) resolveResponseSchema[O any]() *RespSchema {
	state := newRespSchemaState()
	state.router = r
	schema := &RespSchema{state: state}

	typ := reflect.TypeFor[O]()
	baseType := typ
	for baseType.Kind() == reflect.Pointer {
		baseType = baseType.Elem()
	}

	var instance reflect.Value
	if typ.Kind() == reflect.Pointer {
		instance = reflect.New(baseType)
	} else {
		instance = reflect.New(baseType).Elem()
	}

	pointerInstance := instance
	if pointerInstance.Kind() != reflect.Pointer {
		pointerInstance = instance.Addr()
	}

	state.wrapperType = baseType
	if instance.Kind() == reflect.Pointer {
		state.wrapperBase = instance.Elem()
	} else {
		state.wrapperBase = instance
	}

	if provider, ok := reflect.TypeAssert[responseSchemaProvider](pointerInstance); ok {
		provider.applyResponseSchema(schema)
	} else if provider, ok := reflect.TypeAssert[responseSchemaProvider](instance); ok {
		provider.applyResponseSchema(schema)
	}

	schema.scanWrapperHeadersAndCookies()

	if definer, ok := reflect.TypeAssert[ResponseDefiner](pointerInstance); ok {
		definer.DefineRespSchema(schema)
	} else if definer, ok := reflect.TypeAssert[ResponseDefiner](instance); ok {
		definer.DefineRespSchema(schema)
	}

	return schema
}
