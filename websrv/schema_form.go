package websrv

import (
	"fmt"
	"reflect"
)

// FormSchema builds the form request body schema.
type FormSchema struct {
	form *formBody
}

func (f *FormSchema) ContentType(value string) *FormSchema {
	if f == nil || f.form == nil || value == "" {
		return f
	}
	f.form.content = value
	return f
}

func (f *FormSchema) Field(name string) *FieldSchema[any] {
	if !f.usable() {
		return inertField[any]()
	}

	binding, ok := f.form.node.ctx.findTagged("form", func(raw string) bool {
		return raw == name
	})
	if !ok {
		f.form.node.setErr(fmt.Errorf("websrv: field with form:%q not found", name))
		return inertField[any]()
	}
	return propertyField[any](f.form.node, name, binding.field.Type)
}

func (f *FormSchema) FieldFor[T any](field *T) *FieldSchema[T] {
	if !f.usable() || field == nil {
		return inertField[T]()
	}

	node := f.form.node
	path, ok := node.ctx.pathByPointer(reflect.ValueOf(field).Pointer())
	if !ok {
		node.setErr(fmt.Errorf("websrv: form field pointer does not belong to %s", node.ctx.typ))
		return inertField[T]()
	}

	name, ok := path.taggedName("form")
	if !ok {
		last := path.last().field
		node.setErr(fmt.Errorf("websrv: field %s has no form tag", last.Name))
		return inertField[T]()
	}

	last := path.last().field
	return propertyField[T](node, name, last.Type)
}

type formBody struct {
	node    *schemaNode
	used    bool
	content string
}

func newFormBody() formBody {
	return formBody{content: "application/x-www-form-urlencoded"}
}

func (b *formBody) builder(def *requestDefinition) *FormSchema {
	if b.node == nil {
		base := def.ctx.base
		if base.Kind() != reflect.Struct {
			def.setErr(fmt.Errorf("websrv: request type must be a struct"))
			return &FormSchema{}
		}
		b.node = newSchemaNode(
			newEmptyObjectSchema(),
			structContext{typ: base.Type(), base: base},
			def.setErr,
		)
	}

	b.used = true
	return &FormSchema{form: b}
}

func (f *FormSchema) usable() bool {
	return f != nil && f.form != nil && f.form.node != nil
}
