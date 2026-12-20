package websrv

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
	def *requestDefinition
}

// NewReqSchema builds the request schema for definer. A nil pointer is replaced
// with a zero value.
func NewReqSchema(definer RequestDefiner) ReqSchema {
	schema := ReqSchema{def: newRequestDefinition()}

	typ := reflectx.Indirect(reflect.TypeOf(definer))
	isStruct := typ != nil && typ.Kind() == reflect.Struct
	if !isStruct {
		schema.setErr(fmt.Errorf("websrv: request type must be a struct"))
		return schema
	}

	value := reflect.ValueOf(definer)
	root := value
	reusableRoot := value.IsValid() && value.Kind() == reflect.Pointer && !value.IsNil()
	if !reusableRoot {
		root = reflect.New(typ)
	}

	schema.def.ctx = structContext{typ: typ, base: root.Elem()}
	schema.def.body.prepare(schema.def.ctx)

	resolved, ok := reflect.TypeAssert[RequestDefiner](root)
	if !ok {
		schema.setErr(fmt.Errorf("websrv: request %s does not implement RequestDefiner", typ))
		return schema
	}
	resolved.DefineReqSchema(&schema)

	return schema
}

// Err returns the first definition error.
func (r ReqSchema) Err() error {
	if r.def == nil {
		return nil
	}
	return r.def.err
}

// Body returns the JSON request body object builder.
func (r *ReqSchema) Body() *ObjectSchema {
	if r == nil || r.def == nil {
		return &ObjectSchema{}
	}
	return r.def.body.builder(r.def)
}

// Form returns the form request body builder.
func (r *ReqSchema) Form() *FormSchema {
	if r == nil || r.def == nil || !r.def.ctx.base.IsValid() {
		return &FormSchema{}
	}
	return r.def.form.builder(r.def)
}

// RequestBody builds the request body definition, or nil when no body is
// defined.
func (r ReqSchema) RequestBody() *oaspec.RequestBody {
	if r.def == nil {
		return nil
	}
	return r.def.requestBody()
}

type requestDefinition struct {
	ctx    structContext
	err    error
	params parameterRegistry
	body   jsonBody
	form   formBody
}

func newRequestDefinition() *requestDefinition {
	return &requestDefinition{
		params: newParameterRegistry(),
		form:   newFormBody(),
	}
}

func (r *ReqSchema) setErr(err error) {
	if r == nil || r.def == nil {
		return
	}
	r.def.setErr(err)
}

func (d *requestDefinition) setErr(err error) {
	if err == nil {
		return
	}
	if d.err == nil {
		d.err = err
	}
}

type jsonBody struct {
	fieldFound bool
	fieldValue reflect.Value
	required   bool
	root       *schemaNode
}

func (b *jsonBody) prepare(ctx structContext) {
	binding, ok := ctx.findTagged("parse", func(raw string) bool {
		return raw == "json"
	})
	if !ok {
		return
	}

	fieldValue := binding.value
	isNilPointer := fieldValue.Kind() == reflect.Pointer && fieldValue.IsNil() && fieldValue.CanSet()
	if isNilPointer {
		fieldValue.Set(reflect.New(fieldValue.Type().Elem()))
	}

	b.fieldFound = true
	b.fieldValue = fieldValue
	b.required = fieldValue.Type().Kind() != reflect.Pointer
}

func (b *jsonBody) builder(def *requestDefinition) *ObjectSchema {
	if b.root != nil {
		return &ObjectSchema{node: b.root}
	}
	if !b.fieldFound {
		def.setErr(fmt.Errorf("websrv: request %s has no field tagged parse:\"json\"", def.ctx.typ))
		return &ObjectSchema{}
	}

	value := b.fieldValue
	for value.Kind() == reflect.Pointer {
		if value.IsNil() {
			def.setErr(fmt.Errorf("websrv: request body is nil"))
			return &ObjectSchema{}
		}
		value = value.Elem()
	}
	if value.Kind() != reflect.Struct {
		def.setErr(fmt.Errorf("websrv: request body must be a struct, got %s", value.Kind()))
		return &ObjectSchema{}
	}
	if !value.CanAddr() {
		value = reflect.New(value.Type()).Elem()
	}

	b.root = newSchemaNode(
		newEmptyObjectSchema(),
		structContext{typ: value.Type(), base: value},
		def.setErr,
	)
	return &ObjectSchema{node: b.root}
}

func (d *requestDefinition) requestBody() *oaspec.RequestBody {
	content := make(map[string]*oaspec.MediaType)
	required := false

	if root := d.body.root; root != nil {
		slices.Sort(root.schema.Required)
		content["application/json"] = &oaspec.MediaType{
			Schema: null.ValueFromPtr(root.schema),
		}
		required = d.body.required
	}

	if d.form.used && d.form.node != nil {
		slices.Sort(d.form.node.schema.Required)
		content[d.form.content] = &oaspec.MediaType{
			Schema: null.ValueFromPtr(d.form.node.schema),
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
