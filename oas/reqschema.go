package oas

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/guregu/null/v6"
	"github.com/samuelsih/golib/oaspec"
	"github.com/samuelsih/golib/reflectx"
)

// RequestDefiner is implemented by request structs that define OpenAPI
// properties for their tagged fields.
type RequestDefiner interface {
	DefineReqSchema(s *ReqSchema)
}

// ReqSchema collects request parameters and body definitions for one request
// struct.
type ReqSchema struct {
	state *reqSchemaState
}

type reqSchemaState struct {
	typ            reflect.Type
	root           reflect.Value
	err            error
	params         map[string]*paramState
	bodyFieldFound bool
	bodyFieldValue reflect.Value
	bodyRequired   bool
	bodyRoot       *schemaNode
	formRoot       *schemaNode
	formUsed       bool
	formContent    string
}

type paramState struct {
	parameter *oaspec.Parameter
	schema    *oaspec.Schema
}

type schemaNode struct {
	errSink func(error)
	schema  *oaspec.Schema
	typ     reflect.Type
	base    reflect.Value
}

func (n *schemaNode) setErr(err error) {
	if n == nil || n.errSink == nil {
		return
	}
	n.errSink(err)
}

// NewReqSchema builds the request schema for definer. A nil pointer is replaced
// with a zero value.
func NewReqSchema(definer RequestDefiner) ReqSchema {
	schema := ReqSchema{state: &reqSchemaState{
		params:      make(map[string]*paramState),
		formContent: "application/x-www-form-urlencoded",
	}}

	typ := reflectx.Indirect(reflect.TypeOf(definer))
	isStruct := typ != nil && typ.Kind() == reflect.Struct
	if !isStruct {
		schema.setErr(fmt.Errorf("oas: request type must be a struct"))
		return schema
	}

	schema.state.typ = typ

	value := reflect.ValueOf(definer)
	root := value
	reusableRoot := value.IsValid() && value.Kind() == reflect.Pointer && !value.IsNil()
	if !reusableRoot {
		root = reflect.New(typ)
	}
	schema.state.root = root

	schema.state.prepareBodyField()

	resolved, ok := reflect.TypeAssert[RequestDefiner](root)
	if !ok {
		schema.setErr(fmt.Errorf("oas: request %s does not implement RequestDefiner", typ))
		return schema
	}
	resolved.DefineReqSchema(&schema)

	return schema
}

// Err returns the first definition error.
func (r ReqSchema) Err() error {
	if r.state == nil {
		return nil
	}
	return r.state.err
}

func (r ReqSchema) setErr(err error) {
	r.state.setErr(err)
}

func (s *reqSchemaState) setErr(err error) {
	if s.err == nil {
		s.err = err
	}
}

func (s *reqSchemaState) prepareBodyField() {
	value := s.root.Elem()
	_, fieldValue, ok := findTaggedField(value.Type(), value, "parse", func(raw string) bool {
		return raw == "json"
	})
	if !ok {
		return
	}

	isNilPointer := fieldValue.Kind() == reflect.Pointer && fieldValue.IsNil() && fieldValue.CanSet()
	if isNilPointer {
		fieldValue.Set(reflect.New(fieldValue.Type().Elem()))
	}

	s.bodyFieldFound = true
	s.bodyFieldValue = fieldValue
	s.bodyRequired = fieldValue.Type().Kind() != reflect.Pointer
}

// Body returns the JSON request body object builder.
func (r *ReqSchema) Body() *ObjectSchema {
	if r.state == nil {
		return &ObjectSchema{}
	}
	if r.state.bodyRoot != nil {
		return &ObjectSchema{node: r.state.bodyRoot}
	}
	if !r.state.bodyFieldFound {
		r.setErr(fmt.Errorf("oas: request %s has no field tagged parse:\"json\"", r.state.typ))
		return &ObjectSchema{}
	}

	value := r.state.bodyFieldValue
	for value.Kind() == reflect.Pointer {
		if value.IsNil() {
			r.setErr(fmt.Errorf("oas: request body is nil"))
			return &ObjectSchema{}
		}
		value = value.Elem()
	}
	if value.Kind() != reflect.Struct {
		r.setErr(fmt.Errorf("oas: request body must be a struct, got %s", value.Kind()))
		return &ObjectSchema{}
	}

	if !value.CanAddr() {
		value = reflect.New(value.Type()).Elem()
	}

	node := &schemaNode{
		errSink: r.state.setErr,
		schema: &oaspec.Schema{
			Type:       oaspec.Types{oaspec.TypeObject},
			Properties: make(map[string]*oaspec.Schema),
		},
		typ:  value.Type(),
		base: value,
	}
	r.state.bodyRoot = node
	return &ObjectSchema{node: node}
}

// Form returns the form request body builder.
func (r *ReqSchema) Form() *FormSchema {
	hasState := r.state != nil && r.state.root.IsValid()
	if !hasState {
		return &FormSchema{}
	}
	if r.state.formRoot == nil {
		base := r.state.root.Elem()
		if base.Kind() != reflect.Struct {
			r.setErr(fmt.Errorf("oas: request type must be a struct"))
			return &FormSchema{}
		}
		r.state.formRoot = &schemaNode{
			errSink: r.state.setErr,
			schema: &oaspec.Schema{
				Type:       oaspec.Types{oaspec.TypeObject},
				Properties: make(map[string]*oaspec.Schema),
			},
			typ:  base.Type(),
			base: base,
		}
	}
	r.state.formUsed = true
	return &FormSchema{schema: r, node: r.state.formRoot}
}

// Path registers a path parameter by its path tag value.
func (r *ReqSchema) Path(name string) *ParameterSchema[any] {
	return r.parameterByName(name, oaspec.PositionPath, "path")
}

// PathFor registers a path parameter by its Go field pointer.
func (r *ReqSchema) PathFor[T any](field *T) *ParameterSchema[T] {
	return parameterFor[T](r, field, oaspec.PositionPath, "path")
}

// QueryParam registers a query parameter by its query tag value.
func (r *ReqSchema) QueryParam(name string) *ParameterSchema[any] {
	return r.parameterByName(name, oaspec.PositionQuery, "query")
}

// QueryParamFor registers a query parameter by its Go field pointer.
func (r *ReqSchema) QueryParamFor[T any](field *T) *ParameterSchema[T] {
	return parameterFor[T](r, field, oaspec.PositionQuery, "query")
}

// Header registers a header parameter by its header tag value.
func (r *ReqSchema) Header(name string) *ParameterSchema[any] {
	return r.parameterByName(name, oaspec.PositionHeader, "header")
}

// HeaderFor registers a header parameter by its Go field pointer.
func (r *ReqSchema) HeaderFor[T any](field *T) *ParameterSchema[T] {
	return parameterFor[T](r, field, oaspec.PositionHeader, "header")
}

// Cookie registers a cookie parameter by its cookie tag value.
func (r *ReqSchema) Cookie(name string) *ParameterSchema[any] {
	return r.parameterByName(name, oaspec.PositionCookie, "cookie")
}

// CookieFor registers a cookie parameter by its Go field pointer.
func (r *ReqSchema) CookieFor[T any](field *T) *ParameterSchema[T] {
	return parameterFor[T](r, field, oaspec.PositionCookie, "cookie")
}

func (r *ReqSchema) parameterByName(name string, in oaspec.Position, tag string) *ParameterSchema[any] {
	hasType := r.state != nil && r.state.typ != nil
	if !hasType {
		return inertParameter[any]()
	}
	field, _, ok := findTaggedField(r.state.typ, r.state.root.Elem(), tag, func(raw string) bool {
		return raw == name
	})
	if !ok {
		r.setErr(fmt.Errorf("oas: field with %s:%q not found", tag, name))
		return inertParameter[any]()
	}
	state := r.parameterState(name, in, field.Type)
	return &ParameterSchema[any]{valueSchema: &valueSchema[any]{
		schema: state.schema,
		param:  state.parameter,
	}}
}

func parameterFor[T any](r *ReqSchema, field *T, in oaspec.Position, tag string) *ParameterSchema[T] {
	hasType := r.state != nil && r.state.typ != nil
	if !hasType {
		return inertParameter[T]()
	}
	if field == nil {
		r.setErr(fmt.Errorf("oas: %s field pointer is nil", tag))
		return inertParameter[T]()
	}
	path, ok := resolveFieldPath(r.state.root.Elem(), r.state.typ, reflect.ValueOf(field).Pointer())
	if !ok {
		r.setErr(fmt.Errorf("oas: %s field pointer does not belong to %s", tag, r.state.typ))
		return inertParameter[T]()
	}
	last := path[len(path)-1]
	name, ok := reflectx.GetTagValueAs[string](last.field, tag)
	hasName := ok && name != ""
	if !hasName {
		r.setErr(fmt.Errorf("oas: field %s has no %s tag", last.field.Name, tag))
		return inertParameter[T]()
	}
	state := r.parameterState(name, in, last.field.Type)
	return &ParameterSchema[T]{valueSchema: &valueSchema[T]{
		schema: state.schema,
		param:  state.parameter,
	}}
}

func (r *ReqSchema) parameterState(name string, in oaspec.Position, typ reflect.Type) *paramState {
	key := string(in) + "." + name
	if existing := r.state.params[key]; existing != nil {
		return existing
	}

	schema := schemaForType(typ)
	var parameter *oaspec.Parameter
	switch in {
	case oaspec.PositionPath:
		parameter = oaspec.PathParameter(name, schema)
	case oaspec.PositionQuery:
		parameter = oaspec.QueryParameter(name, schema, false)
	case oaspec.PositionHeader:
		parameter = oaspec.HeaderParameter(name, schema, false)
	case oaspec.PositionCookie:
		parameter = oaspec.CookieParameter(name, schema, false)
	default:
		r.setErr(fmt.Errorf("oas: unsupported parameter position %q", in))
		parameter = oaspec.QueryParameter(name, schema, false)
	}

	state := &paramState{parameter: parameter, schema: schema}
	r.state.params[key] = state
	return state
}

// ParameterComponents returns the reusable parameter definitions.
func (r ReqSchema) ParameterComponents() map[string]*oaspec.Parameter {
	components := make(map[string]*oaspec.Parameter)
	if r.state == nil {
		return components
	}
	for key, state := range r.state.params {
		if len(state.parameter.Content) == 0 {
			state.parameter.Schema = null.ValueFromPtr(state.schema)
		}
		components[key] = state.parameter
	}
	return components
}

// ParameterReferences returns sorted references to the registered parameters.
func (r ReqSchema) ParameterReferences() []*oaspec.Parameter {
	hasParams := r.state != nil && len(r.state.params) > 0
	if !hasParams {
		return nil
	}

	keys := make([]string, 0, len(r.state.params))
	for key := range r.state.params {
		keys = append(keys, key)
	}
	slices.Sort(keys)

	refs := make([]*oaspec.Parameter, 0, len(keys))
	for _, key := range keys {
		ref := &oaspec.Parameter{}
		ref.Ref = "#/components/parameters/" + key
		refs = append(refs, ref)
	}
	return refs
}

// RequestBody builds the request body definition, or nil when no body is
// defined.
func (r ReqSchema) RequestBody() *oaspec.RequestBody {
	if r.state == nil {
		return nil
	}

	content := make(map[string]*oaspec.MediaType)
	required := false

	if r.state.bodyRoot != nil {
		slices.Sort(r.state.bodyRoot.schema.Required)
		content["application/json"] = &oaspec.MediaType{
			Schema: null.ValueFromPtr(r.state.bodyRoot.schema),
		}
		required = r.state.bodyRequired
	}

	hasForm := r.state.formRoot != nil && r.state.formUsed
	if hasForm {
		slices.Sort(r.state.formRoot.schema.Required)
		content[r.state.formContent] = &oaspec.MediaType{
			Schema: null.ValueFromPtr(r.state.formRoot.schema),
		}
	}

	if len(content) == 0 {
		return nil
	}

	return &oaspec.RequestBody{
		Required: required,
		Content:  content,
	}
}

// ObjectSchema builds the schema of a Go struct value.
type ObjectSchema struct {
	node *schemaNode
}

func newFieldSchema[T any](parent, prop *oaspec.Schema, name string) *FieldSchema[T] {
	return &FieldSchema[T]{valueSchema: &valueSchema[T]{
		schema: prop,
		markRequired: func() {
			parent.Required = appendUnique(parent.Required, name)
		},
	}}
}

func (o *ObjectSchema) namedField(name string) (reflect.StructField, *oaspec.Schema, *oaspec.Schema, string, bool) {
	field, ok := findJSONField(o.node.typ, name)
	if !ok {
		o.node.setErr(fmt.Errorf("oas: field %q not found in %s", name, o.node.typ))
		return reflect.StructField{}, nil, nil, "", false
	}

	jsonName, ok := jsonPropertyName(field)
	if !ok {
		o.node.setErr(fmt.Errorf("oas: field %s cannot be serialized", field.Name))
		return reflect.StructField{}, nil, nil, "", false
	}

	parent := ensurePropertyParent(o.node.schema, jsonName, field.Type)
	return field, parent, parent.Properties[jsonName], jsonName, true
}

func (o *ObjectSchema) propertyFor(field any) (reflect.StructField, *oaspec.Schema, *oaspec.Schema, string, bool) {
	if field == nil {
		o.node.setErr(fmt.Errorf("oas: field pointer is nil"))
		return reflect.StructField{}, nil, nil, "", false
	}

	path, ok := resolveFieldPath(o.node.base, o.node.typ, reflect.ValueOf(field).Pointer())
	if !ok {
		o.node.setErr(fmt.Errorf("oas: field pointer does not belong to %s", o.node.typ))
		return reflect.StructField{}, nil, nil, "", false
	}

	parent, propSchema, ok := o.ensureProperty(path)
	if !ok {
		o.node.setErr(fmt.Errorf("oas: field pointer cannot be serialized"))
		return reflect.StructField{}, nil, nil, "", false
	}

	last := path[len(path)-1]
	name, _ := jsonPropertyName(last.field)
	return last.field, parent, propSchema, name, true
}

func (o *ObjectSchema) Field(name string) *FieldSchema[any] {
	usable := o != nil && o.node != nil
	if !usable {
		return inertField[any]()
	}
	_, parent, propSchema, jsonName, ok := o.namedField(name)
	if !ok {
		return inertField[any]()
	}
	return newFieldSchema[any](parent, propSchema, jsonName)
}

func (o *ObjectSchema) FieldFor[T any](field *T) *FieldSchema[T] {
	usable := o != nil && o.node != nil
	if !usable {
		return inertField[T]()
	}
	path, ok := o.pathFor(field)
	if !ok {
		return inertField[T]()
	}
	return o.fieldFromPath[T](path)
}

func (o *ObjectSchema) pathFor(field any) ([]resolvedField, bool) {
	if field == nil {
		o.node.setErr(fmt.Errorf("oas: field pointer is nil"))
		return nil, false
	}
	path, ok := resolveFieldPath(o.node.base, o.node.typ, reflect.ValueOf(field).Pointer())
	if !ok {
		o.node.setErr(fmt.Errorf("oas: field pointer does not belong to %s", o.node.typ))
		return nil, false
	}
	return path, true
}

func (o *ObjectSchema) fieldFromPath[T any](path []resolvedField) *FieldSchema[T] {
	parent := o.node.schema
	for i := 0; i < len(path)-1; i++ {
		if isFlattenedField(path[i].field) {
			continue
		}
		name, ok := jsonPropertyName(path[i].field)
		if !ok {
			o.node.setErr(fmt.Errorf("oas: field %s cannot be serialized", path[i].field.Name))
			return inertField[T]()
		}
		parent = ensureObjectProperty(parent, name, path[i].field.Type)
	}

	last := path[len(path)-1]
	name, ok := jsonPropertyName(last.field)
	if !ok {
		o.node.setErr(fmt.Errorf("oas: field %s cannot be serialized", last.field.Name))
		return inertField[T]()
	}
	ensurePropertyParent(parent, name, last.field.Type)
	return newFieldSchema[T](parent, parent.Properties[name], name)
}

func (o *ObjectSchema) Object(name string, build func(*ObjectSchema)) *FieldSchema[any] {
	usable := o != nil && o.node != nil
	if !usable {
		return inertField[any]()
	}
	field, parent, propSchema, jsonName, ok := o.namedField(name)
	if !ok {
		return inertField[any]()
	}

	fieldType := indirectType(field.Type)
	if fieldType.Kind() != reflect.Struct {
		o.node.setErr(fmt.Errorf("oas: field %s is not a struct", field.Name))
	} else if build != nil {
		o.buildObject(propSchema, fieldType, build)
	}
	return newFieldSchema[any](parent, propSchema, jsonName)
}

func (o *ObjectSchema) ObjectFor[S any](field any, build func(*ObjectSchema, *S)) *FieldSchema[any] {
	usable := o != nil && o.node != nil
	if !usable {
		return inertField[any]()
	}
	_, parent, propSchema, name, ok := o.propertyFor(field)
	if !ok {
		return inertField[any]()
	}

	sample := new(S)
	if build != nil {
		build(&ObjectSchema{node: &schemaNode{
			errSink: o.node.errSink,
			schema:  propSchema,
			typ:     reflect.TypeFor[S](),
			base:    reflect.ValueOf(sample).Elem(),
		}}, sample)
	}
	return newFieldSchema[any](parent, propSchema, name)
}

func (o *ObjectSchema) buildObject(schema *oaspec.Schema, typ reflect.Type, build func(*ObjectSchema)) {
	build(&ObjectSchema{node: &schemaNode{
		errSink: o.node.errSink,
		schema:  schema,
		typ:     typ,
		base:    reflect.New(typ).Elem(),
	}})
}

func (o *ObjectSchema) Array(name string, build func(*ObjectSchema)) *FieldSchema[any] {
	usable := o != nil && o.node != nil
	if !usable {
		return inertField[any]()
	}
	field, parent, propSchema, jsonName, ok := o.namedField(name)
	if !ok {
		return inertField[any]()
	}
	if items, ok := o.arrayItems(field, propSchema); ok {
		o.buildArray(field, items, build)
	}
	return newFieldSchema[any](parent, propSchema, jsonName)
}

func (o *ObjectSchema) ArrayFor[S any](field any, build func(*ObjectSchema, *S)) *FieldSchema[any] {
	usable := o != nil && o.node != nil
	if !usable {
		return inertField[any]()
	}
	last, parent, propSchema, name, ok := o.propertyFor(field)
	if !ok {
		return inertField[any]()
	}
	items, ok := o.arrayItems(last, propSchema)
	if !ok {
		return inertField[any]()
	}

	sample := new(S)
	if build != nil {
		build(&ObjectSchema{node: &schemaNode{
			errSink: o.node.errSink,
			schema:  items,
			typ:     reflect.TypeFor[S](),
			base:    reflect.ValueOf(sample).Elem(),
		}}, sample)
	}
	return newFieldSchema[any](parent, propSchema, name)
}

func (o *ObjectSchema) arrayItems(field reflect.StructField, propSchema *oaspec.Schema) (*oaspec.Schema, bool) {
	items, ok := ensureItems(propSchema, field.Type)
	if !ok {
		o.node.setErr(fmt.Errorf("oas: field %s is not an array", field.Name))
		return nil, false
	}
	return items, true
}

func (o *ObjectSchema) buildArray(field reflect.StructField, items *oaspec.Schema, build func(*ObjectSchema)) {
	if build == nil {
		return
	}
	elemType := arrayElemType(field.Type)
	isStruct := elemType != nil && elemType.Kind() == reflect.Struct
	if !isStruct {
		o.node.setErr(fmt.Errorf("oas: array element of %s is not a struct", field.Name))
		return
	}
	o.buildObject(items, elemType, build)
}

func (o *ObjectSchema) Map(name string, build func(*ObjectSchema)) *FieldSchema[any] {
	usable := o != nil && o.node != nil
	if !usable {
		return inertField[any]()
	}
	field, parent, propSchema, jsonName, ok := o.namedField(name)
	if !ok {
		return inertField[any]()
	}
	if values, ok := o.mapValues(field, propSchema); ok {
		o.buildMap(field, values, build)
	}
	return newFieldSchema[any](parent, propSchema, jsonName)
}

func (o *ObjectSchema) MapFor[S any](field any, build func(*ObjectSchema, *S)) *FieldSchema[any] {
	usable := o != nil && o.node != nil
	if !usable {
		return inertField[any]()
	}
	last, parent, propSchema, name, ok := o.propertyFor(field)
	if !ok {
		return inertField[any]()
	}
	values, ok := o.mapValues(last, propSchema)
	if !ok {
		return inertField[any]()
	}

	sample := new(S)
	if build != nil {
		build(&ObjectSchema{node: &schemaNode{
			errSink: o.node.errSink,
			schema:  values,
			typ:     reflect.TypeFor[S](),
			base:    reflect.ValueOf(sample).Elem(),
		}}, sample)
	}
	return newFieldSchema[any](parent, propSchema, name)
}

func (o *ObjectSchema) mapValues(field reflect.StructField, propSchema *oaspec.Schema) (*oaspec.Schema, bool) {
	values, ok := ensureAdditionalProperties(propSchema, field.Type)
	if !ok {
		o.node.setErr(fmt.Errorf("oas: field %s is not a map", field.Name))
		return nil, false
	}
	return values, true
}

func (o *ObjectSchema) buildMap(field reflect.StructField, values *oaspec.Schema, build func(*ObjectSchema)) {
	if build == nil {
		return
	}
	elemType := mapElemType(field.Type)
	isStruct := elemType != nil && elemType.Kind() == reflect.Struct
	if !isStruct {
		o.node.setErr(fmt.Errorf("oas: map value of %s is not a struct", field.Name))
		return
	}
	o.buildObject(values, elemType, build)
}

func (o *ObjectSchema) ensureProperty(path []resolvedField) (*oaspec.Schema, *oaspec.Schema, bool) {
	parent := o.node.schema
	for i := 0; i < len(path)-1; i++ {
		if isFlattenedField(path[i].field) {
			continue
		}
		name, ok := jsonPropertyName(path[i].field)
		if !ok {
			return nil, nil, false
		}
		parent = ensureObjectProperty(parent, name, path[i].field.Type)
	}

	last := path[len(path)-1]
	name, ok := jsonPropertyName(last.field)
	if !ok {
		return nil, nil, false
	}
	parent = ensurePropertyParent(parent, name, last.field.Type)
	return parent, parent.Properties[name], true
}

// FormSchema builds the form request body schema.
type FormSchema struct {
	schema *ReqSchema
	node   *schemaNode
}

func (f *FormSchema) ContentType(value string) *FormSchema {
	usable := f != nil && f.schema != nil && value != ""
	if !usable {
		return f
	}
	f.schema.state.formContent = value
	return f
}

func (f *FormSchema) Field(name string) *FieldSchema[any] {
	usable := f != nil && f.node != nil
	if !usable {
		return inertField[any]()
	}
	field, _, ok := findTaggedField(f.node.typ, f.node.base, "form", func(raw string) bool {
		return raw == name
	})
	if !ok {
		f.schema.setErr(fmt.Errorf("oas: field with form:%q not found", name))
		return inertField[any]()
	}
	return propertyField[any](f.node.schema, name, field.Type)
}

func (f *FormSchema) FieldFor[T any](field *T) *FieldSchema[T] {
	usable := f != nil && f.node != nil && field != nil
	if !usable {
		return inertField[T]()
	}
	path, ok := resolveFieldPath(f.node.base, f.node.typ, reflect.ValueOf(field).Pointer())
	if !ok {
		f.schema.setErr(fmt.Errorf("oas: form field pointer does not belong to %s", f.node.typ))
		return inertField[T]()
	}
	last := path[len(path)-1]
	name, ok := reflectx.GetTagValueAs[string](last.field, "form")
	hasName := ok && name != ""
	if !hasName {
		f.schema.setErr(fmt.Errorf("oas: field %s has no form tag", last.field.Name))
		return inertField[T]()
	}
	return propertyField[T](f.node.schema, name, last.field.Type)
}

// ParameterSchema is a fluent parameter definition.
type ParameterSchema[T any] struct {
	*valueSchema[T]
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

// FieldSchema is a fluent property schema definition.
type FieldSchema[T any] struct {
	*valueSchema[T]
}

type valueSchema[T any] struct {
	schema       *oaspec.Schema
	param        *oaspec.Parameter
	header       *oaspec.Header
	markRequired func()
}

func inertField[T any]() *FieldSchema[T] {
	return &FieldSchema[T]{valueSchema: &valueSchema[T]{schema: &oaspec.Schema{}}}
}

func inertParameter[T any]() *ParameterSchema[T] {
	return &ParameterSchema[T]{valueSchema: &valueSchema[T]{
		schema: &oaspec.Schema{},
		param:  &oaspec.Parameter{},
	}}
}

func propertyField[T any](parent *oaspec.Schema, name string, typ reflect.Type) *FieldSchema[T] {
	ensurePropertyParent(parent, name, typ)
	return newFieldSchema[T](parent, parent.Properties[name], name)
}

func ensureObjectProperty(parent *oaspec.Schema, name string, typ reflect.Type) *oaspec.Schema {
	parent = ensurePropertyParent(parent, name, typ)
	return parent.Properties[name]
}

func ensurePropertyParent(parent *oaspec.Schema, name string, typ reflect.Type) *oaspec.Schema {
	if parent.Properties == nil {
		parent.Properties = make(map[string]*oaspec.Schema)
	}
	if parent.Properties[name] == nil {
		parent.Properties[name] = schemaForType(typ)
	}
	return parent
}

func (s *valueSchema[T]) Schema(value *oaspec.Schema) *valueSchema[T] {
	if value != nil {
		*s.schema = *value
	}
	if s.param != nil {
		s.param.SetSchema(s.schema)
	}
	if s.header != nil {
		s.header.SetSchema(s.schema)
	}
	return s
}

func (s *valueSchema[T]) Description(value string) *valueSchema[T] {
	switch {
	case s.param != nil:
		s.param.Description = value
	case s.header != nil:
		s.header.Description = value
	default:
		s.schema.Description = value
	}
	return s
}

func (s *valueSchema[T]) Required() *valueSchema[T] {
	if s.param != nil {
		s.param.Required = true
	}
	if s.header != nil {
		s.header.Required = true
	}
	if s.markRequired != nil {
		s.markRequired()
	}
	return s
}

func (s *valueSchema[T]) Nullable() *valueSchema[T] {
	if s.schema.Ref != "" {
		*s.schema = *withNullableSchema(s.schema)
		return s
	}
	if !s.schema.Type.Has(oaspec.TypeNull) {
		s.schema.Type = append(s.schema.Type, oaspec.TypeNull)
	}
	return s
}

func (s *valueSchema[T]) Deprecated() *valueSchema[T] {
	if s.param != nil {
		s.param.Deprecated = true
	}
	if s.header != nil {
		s.header.Deprecated = true
	}
	s.schema.Deprecated = true
	return s
}

func (s *valueSchema[T]) Default(value T) *valueSchema[T] {
	s.schema.Default = value
	return s
}

func (s *valueSchema[T]) Example(value T) *valueSchema[T] {
	switch {
	case s.param != nil:
		s.param.Example = value
	case s.header != nil:
		s.header.Example = value
	default:
		s.schema.Example = value
	}
	return s
}

func (s *valueSchema[T]) NamedExample(name string, value T) *valueSchema[T] {
	switch {
	case s.param != nil:
		if name == "" {
			name = nextExampleName(s.param.Examples)
		}
		s.param.AddExample(name, &oaspec.Example{Value: value})
	case s.header != nil:
		if name == "" {
			name = nextExampleName(s.header.Examples)
		}
		s.header.AddExample(name, &oaspec.Example{Value: value})
	default:
		s.schema.Examples = append(s.schema.Examples, value)
	}
	return s
}

func (s *valueSchema[T]) Examples(values ...T) *valueSchema[T] {
	switch {
	case s.param != nil:
		for _, value := range values {
			s.param.AddExample(nextExampleName(s.param.Examples), &oaspec.Example{Value: value})
		}
	case s.header != nil:
		for _, value := range values {
			s.header.AddExample(nextExampleName(s.header.Examples), &oaspec.Example{Value: value})
		}
	default:
		for _, value := range values {
			s.schema.Examples = append(s.schema.Examples, value)
		}
	}
	return s
}

func nextExampleName(examples map[string]*oaspec.Example) string {
	for i := 1; ; i++ {
		name := fmt.Sprintf("example%d", i)
		if _, ok := examples[name]; !ok {
			return name
		}
	}
}

func (s *valueSchema[T]) Enum(values ...T) *valueSchema[T] {
	s.schema.Enum = make([]any, len(values))
	for i, value := range values {
		s.schema.Enum[i] = value
	}
	return s
}

func (s *valueSchema[T]) Const(value T) *valueSchema[T] {
	s.schema.Const = value
	return s
}

func (s *valueSchema[T]) Type(values ...string) *valueSchema[T] {
	types := make(oaspec.Types, len(values))
	for i, value := range values {
		types[i] = oaspec.Type(value)
	}
	s.schema.Type = types
	return s
}

func (s *valueSchema[T]) Format(value string) *valueSchema[T] {
	s.schema.Format = value
	return s
}

func (s *valueSchema[T]) Title(value string) *valueSchema[T] {
	s.schema.Title = value
	return s
}

func (s *valueSchema[T]) Minimum(value float64) *valueSchema[T] {
	s.schema.Minimum = null.FloatFrom(value)
	return s
}

func (s *valueSchema[T]) Maximum(value float64) *valueSchema[T] {
	s.schema.Maximum = null.FloatFrom(value)
	return s
}

func (s *valueSchema[T]) ExclusiveMinimum(value float64) *valueSchema[T] {
	s.schema.ExclusiveMinimum = oaspec.ExclusiveNumber(value)
	return s
}

func (s *valueSchema[T]) ExclusiveMaximum(value float64) *valueSchema[T] {
	s.schema.ExclusiveMaximum = oaspec.ExclusiveNumber(value)
	return s
}

func (s *valueSchema[T]) MultipleOf(value float64) *valueSchema[T] {
	s.schema.MultipleOf = null.FloatFrom(value)
	return s
}

func (s *valueSchema[T]) MinLength(value int) *valueSchema[T] {
	s.schema.MinLength = countValue(value)
	return s
}

func (s *valueSchema[T]) MaxLength(value int) *valueSchema[T] {
	s.schema.MaxLength = countValue(value)
	return s
}

func (s *valueSchema[T]) Pattern(value string) *valueSchema[T] {
	s.schema.Pattern = value
	return s
}

func (s *valueSchema[T]) MinItems(value int) *valueSchema[T] {
	s.schema.MinItems = countValue(value)
	return s
}

func (s *valueSchema[T]) MaxItems(value int) *valueSchema[T] {
	s.schema.MaxItems = countValue(value)
	return s
}

func (s *valueSchema[T]) UniqueItems(value bool) *valueSchema[T] {
	s.schema.UniqueItems = value
	return s
}

func (s *valueSchema[T]) MinContains(value int) *valueSchema[T] {
	s.schema.MinContains = countValue(value)
	return s
}

func (s *valueSchema[T]) MaxContains(value int) *valueSchema[T] {
	s.schema.MaxContains = countValue(value)
	return s
}

func (s *valueSchema[T]) MinProperties(value int) *valueSchema[T] {
	s.schema.MinProperties = countValue(value)
	return s
}

func (s *valueSchema[T]) MaxProperties(value int) *valueSchema[T] {
	s.schema.MaxProperties = countValue(value)
	return s
}

func (s *valueSchema[T]) ContentEncoding(value string) *valueSchema[T] {
	s.schema.ContentEncoding = value
	return s
}

func (s *valueSchema[T]) ContentMediaType(value string) *valueSchema[T] {
	s.schema.ContentMediaType = value
	return s
}

func (s *valueSchema[T]) ReadOnly(value bool) *valueSchema[T] {
	s.schema.ReadOnly = value
	return s
}

func (s *valueSchema[T]) WriteOnly(value bool) *valueSchema[T] {
	s.schema.WriteOnly = value
	return s
}

func (s *valueSchema[T]) Extensions(value map[string]any) *valueSchema[T] {
	switch {
	case s.param != nil:
		for key, item := range value {
			s.param.AddExtension(key, item)
		}
	case s.header != nil:
		for key, item := range value {
			s.header.AddExtension(key, item)
		}
	default:
		for key, item := range value {
			s.schema.AddExtension(key, item)
		}
	}
	return s
}

type resolvedField struct {
	field reflect.StructField
}

func findTaggedField(typ reflect.Type, base reflect.Value, tag string, match func(string) bool) (reflect.StructField, reflect.Value, bool) {
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		unexported := field.PkgPath != "" && !field.Anonymous
		if unexported {
			continue
		}

		value := base.Field(i)
		raw, hasTag := reflectx.GetTagValueAs[string](field, tag)
		matches := hasTag && match(raw)
		if matches {
			return field, value, true
		}

		if field.Anonymous {
			childType := field.Type
			childValue := value
			if childType.Kind() == reflect.Pointer {
				if childValue.IsNil() {
					continue
				}
				childType = childType.Elem()
				childValue = childValue.Elem()
			}
			if childType.Kind() == reflect.Struct {
				if found, foundValue, ok := findTaggedField(childType, childValue, tag, match); ok {
					return found, foundValue, true
				}
			}
		}
	}
	return reflect.StructField{}, reflect.Value{}, false
}

func findJSONField(typ reflect.Type, name string) (reflect.StructField, bool) {
	var (
		found reflect.StructField
		ok    bool
	)
	reflectx.WalkFields(typ, isFlattenedField, func(field reflect.StructField) {
		skip := ok || field.PkgPath != ""
		if skip {
			return
		}
		jsonField := reflectx.JSONFieldOf(field)
		matches := !jsonField.Skip && jsonField.Name == name
		if !matches {
			return
		}
		found = field
		ok = true
	})
	return found, ok
}

func isFlattenedField(field reflect.StructField) bool {
	if !field.Anonymous {
		return false
	}

	jsonField := reflectx.JSONFieldOf(field)
	flattened := !jsonField.Skip && jsonField.Name == field.Name &&
		indirectType(field.Type).Kind() == reflect.Struct
	return flattened
}

func jsonPropertyName(field reflect.StructField) (string, bool) {
	jsonField := reflectx.JSONFieldOf(field)
	validName := !jsonField.Skip && jsonField.Name != ""
	if !validName {
		return "", false
	}
	return jsonField.Name, true
}

func resolveFieldPath(base reflect.Value, typ reflect.Type, ptr uintptr) ([]resolvedField, bool) {
	addressable := base.IsValid() && base.CanAddr()
	if !addressable {
		return nil, false
	}
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		unexported := field.PkgPath != "" && !field.Anonymous
		if unexported {
			continue
		}
		value := base.Field(i)
		if !value.CanAddr() {
			continue
		}
		if value.Addr().Pointer() == ptr {
			return []resolvedField{{field: field}}, true
		}

		switch value.Kind() {
		case reflect.Struct:
			if path, ok := resolveFieldPath(value, field.Type, ptr); ok {
				return append([]resolvedField{{field: field}}, path...), true
			}
		case reflect.Pointer:
			isStructPointer := !value.IsNil() && value.Elem().Kind() == reflect.Struct
			if !isStructPointer {
				continue
			}
			if path, ok := resolveFieldPath(value.Elem(), field.Type.Elem(), ptr); ok {
				return append([]resolvedField{{field: field}}, path...), true
			}
		}
	}
	return nil, false
}

func ensureItems(propSchema *oaspec.Schema, fieldType reflect.Type) (*oaspec.Schema, bool) {
	elemType := indirectType(fieldType)
	isArray := elemType.Kind() == reflect.Slice || elemType.Kind() == reflect.Array
	if !isArray {
		return nil, false
	}
	if propSchema.Items == nil {
		propSchema.Items = schemaForType(elemType.Elem())
	}
	return propSchema.Items, true
}

func ensureAdditionalProperties(propSchema *oaspec.Schema, fieldType reflect.Type) (*oaspec.Schema, bool) {
	elemType := indirectType(fieldType)
	if elemType.Kind() != reflect.Map {
		return nil, false
	}
	if propSchema.AdditionalProperties == nil {
		propSchema.AdditionalProperties = &oaspec.SchemaOrBool{Allows: true}
	}
	if propSchema.AdditionalProperties.Schema == nil {
		propSchema.AdditionalProperties.Schema = schemaForType(elemType.Elem())
	}
	return propSchema.AdditionalProperties.Schema, true
}

func indirectType(t reflect.Type) reflect.Type {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t
}

func arrayElemType(t reflect.Type) reflect.Type {
	t = indirectType(t)
	isArray := t.Kind() == reflect.Slice || t.Kind() == reflect.Array
	if !isArray {
		return nil
	}
	elem := t.Elem()
	for elem.Kind() == reflect.Pointer {
		elem = elem.Elem()
	}
	return elem
}

func mapElemType(t reflect.Type) reflect.Type {
	t = indirectType(t)
	if t.Kind() != reflect.Map {
		return nil
	}
	elem := t.Elem()
	for elem.Kind() == reflect.Pointer {
		elem = elem.Elem()
	}
	return elem
}

func appendUnique(values []string, value string) []string {
	for _, current := range values {
		if current == value {
			return values
		}
	}
	return append(values, value)
}
