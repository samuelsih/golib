package websrv

import (
	"fmt"
	"reflect"

	"github.com/samuelsih/golib/oaspec"
)

// ObjectSchema builds the schema of a Go struct value.
type ObjectSchema struct {
	node *schemaNode
}

func (o *ObjectSchema) Field(name string) *FieldSchema[any] {
	if !o.usable() {
		return inertField[any]()
	}
	target, ok := o.namedProperty(name)
	if !ok {
		return inertField[any]()
	}
	return newFieldSchema[any](target.parent, target.schema, target.name)
}

func (o *ObjectSchema) FieldFor[T any](field *T) *FieldSchema[T] {
	if !o.usable() {
		return inertField[T]()
	}
	path, ok := o.pointerPath(field)
	if !ok {
		return inertField[T]()
	}
	target, err := o.node.propertyForPath(path)
	if err != nil {
		o.node.setErr(err)
		return inertField[T]()
	}
	return newFieldSchema[T](target.parent, target.schema, target.name)
}

func (o *ObjectSchema) Object(name string, build func(*ObjectSchema)) *FieldSchema[any] {
	if !o.usable() {
		return inertField[any]()
	}
	target, ok := o.namedProperty(name)
	if !ok {
		return inertField[any]()
	}

	fieldType := indirectType(target.field.Type)
	switch {
	case fieldType.Kind() != reflect.Struct:
		o.node.setErr(fmt.Errorf("websrv: field %s is not a struct", target.field.Name))
	case build != nil:
		o.node.buildObject(target.schema, fieldType, build)
	}
	return newFieldSchema[any](target.parent, target.schema, target.name)
}

func (o *ObjectSchema) ObjectFor[S any](field any, build func(*ObjectSchema, *S)) *FieldSchema[any] {
	if !o.usable() {
		return inertField[any]()
	}
	target, ok := o.propertyForPointer(field)
	if !ok {
		return inertField[any]()
	}

	sample := new(S)
	if build != nil {
		node := newSchemaNode(
			target.schema,
			structContext{typ: reflect.TypeFor[S](), base: reflect.ValueOf(sample).Elem()},
			o.node.errSink,
		)
		build(&ObjectSchema{node: node}, sample)
	}
	return newFieldSchema[any](target.parent, target.schema, target.name)
}

func (o *ObjectSchema) Array(name string, build func(*ObjectSchema)) *FieldSchema[any] {
	if !o.usable() {
		return inertField[any]()
	}
	target, ok := o.namedProperty(name)
	if !ok {
		return inertField[any]()
	}
	if items, ok := o.node.arrayItems(target.field, target.schema); ok {
		o.node.buildArray(target.field, items, build)
	}
	return newFieldSchema[any](target.parent, target.schema, target.name)
}

func (o *ObjectSchema) ArrayFor[S any](field any, build func(*ObjectSchema, *S)) *FieldSchema[any] {
	if !o.usable() {
		return inertField[any]()
	}
	target, ok := o.propertyForPointer(field)
	if !ok {
		return inertField[any]()
	}
	items, ok := o.node.arrayItems(target.field, target.schema)
	if !ok {
		return inertField[any]()
	}

	sample := new(S)
	if build != nil {
		node := newSchemaNode(
			items,
			structContext{typ: reflect.TypeFor[S](), base: reflect.ValueOf(sample).Elem()},
			o.node.errSink,
		)
		build(&ObjectSchema{node: node}, sample)
	}
	return newFieldSchema[any](target.parent, target.schema, target.name)
}

func (o *ObjectSchema) Map(name string, build func(*ObjectSchema)) *FieldSchema[any] {
	if !o.usable() {
		return inertField[any]()
	}
	target, ok := o.namedProperty(name)
	if !ok {
		return inertField[any]()
	}
	if values, ok := o.node.mapValues(target.field, target.schema); ok {
		o.node.buildMap(target.field, values, build)
	}
	return newFieldSchema[any](target.parent, target.schema, target.name)
}

func (o *ObjectSchema) MapFor[S any](field any, build func(*ObjectSchema, *S)) *FieldSchema[any] {
	if !o.usable() {
		return inertField[any]()
	}
	target, ok := o.propertyForPointer(field)
	if !ok {
		return inertField[any]()
	}
	values, ok := o.node.mapValues(target.field, target.schema)
	if !ok {
		return inertField[any]()
	}

	sample := new(S)
	if build != nil {
		node := newSchemaNode(
			values,
			structContext{typ: reflect.TypeFor[S](), base: reflect.ValueOf(sample).Elem()},
			o.node.errSink,
		)
		build(&ObjectSchema{node: node}, sample)
	}
	return newFieldSchema[any](target.parent, target.schema, target.name)
}

type schemaNode struct {
	ctx     structContext
	schema  *oaspec.Schema
	errSink func(error)
}

func newSchemaNode(schema *oaspec.Schema, ctx structContext, errSink func(error)) *schemaNode {
	return &schemaNode{ctx: ctx, schema: schema, errSink: errSink}
}

func newEmptyObjectSchema() *oaspec.Schema {
	return &oaspec.Schema{
		Type:       oaspec.Types{oaspec.TypeObject},
		Properties: make(map[string]*oaspec.Schema),
	}
}

func (o *ObjectSchema) usable() bool {
	return o != nil && o.node != nil
}

func (o *ObjectSchema) namedProperty(name string) (propertyTarget, bool) {
	target, err := o.node.propertyByName(name)
	if err != nil {
		o.node.setErr(err)
		return propertyTarget{}, false
	}
	return target, true
}

func (o *ObjectSchema) pointerPath(field any) (fieldPath, bool) {
	if field == nil {
		o.node.setErr(fmt.Errorf("websrv: field pointer is nil"))
		return nil, false
	}
	path, ok := o.node.ctx.pathByPointer(reflect.ValueOf(field).Pointer())
	if !ok {
		o.node.setErr(fmt.Errorf("websrv: field pointer does not belong to %s", o.node.ctx.typ))
		return nil, false
	}
	return path, true
}

func (o *ObjectSchema) propertyForPointer(field any) (propertyTarget, bool) {
	if field == nil {
		o.node.setErr(fmt.Errorf("websrv: field pointer is nil"))
		return propertyTarget{}, false
	}
	path, ok := o.node.ctx.pathByPointer(reflect.ValueOf(field).Pointer())
	if !ok {
		o.node.setErr(fmt.Errorf("websrv: field pointer does not belong to %s", o.node.ctx.typ))
		return propertyTarget{}, false
	}
	target, err := o.node.propertyForPath(path)
	if err != nil {
		o.node.setErr(fmt.Errorf("websrv: field pointer cannot be serialized"))
		return propertyTarget{}, false
	}
	return target, true
}

type propertyTarget struct {
	field  reflect.StructField
	parent *oaspec.Schema
	schema *oaspec.Schema
	name   string
}

func (n *schemaNode) setErr(err error) {
	if n == nil || n.errSink == nil {
		return
	}
	n.errSink(err)
}

func (n *schemaNode) propertyByName(name string) (propertyTarget, error) {
	field, ok := n.ctx.findJSON(name)
	if !ok {
		return propertyTarget{}, fmt.Errorf("websrv: field %q not found in %s", name, n.ctx.typ)
	}

	jsonName, ok := jsonPropertyName(field)
	if !ok {
		return propertyTarget{}, fmt.Errorf("websrv: field %s cannot be serialized", field.Name)
	}

	parent := ensurePropertyParent(n.schema, jsonName, field.Type)
	return propertyTarget{
		field:  field,
		parent: parent,
		schema: parent.Properties[jsonName],
		name:   jsonName,
	}, nil
}

func (n *schemaNode) propertyForPath(path fieldPath) (propertyTarget, error) {
	parent := n.schema
	for i := 0; i < len(path)-1; i++ {
		field := path[i].field
		if isFlattenedField(field) {
			continue
		}

		name, ok := jsonPropertyName(field)
		if !ok {
			return propertyTarget{}, fmt.Errorf("websrv: field %s cannot be serialized", field.Name)
		}
		parent = ensureObjectProperty(parent, name, field.Type)
	}

	last := path.last().field
	name, ok := jsonPropertyName(last)
	if !ok {
		return propertyTarget{}, fmt.Errorf("websrv: field %s cannot be serialized", last.Name)
	}

	parent = ensurePropertyParent(parent, name, last.Type)
	return propertyTarget{
		field:  last,
		parent: parent,
		schema: parent.Properties[name],
		name:   name,
	}, nil
}

func (n *schemaNode) buildObject(schema *oaspec.Schema, typ reflect.Type, build func(*ObjectSchema)) {
	child := &ObjectSchema{node: newSchemaNode(
		schema,
		structContext{typ: typ, base: reflect.New(typ).Elem()},
		n.errSink,
	)}
	build(child)
}

func (n *schemaNode) arrayItems(field reflect.StructField, propSchema *oaspec.Schema) (*oaspec.Schema, bool) {
	elemType := indirectType(field.Type)
	isArray := elemType.Kind() == reflect.Slice || elemType.Kind() == reflect.Array
	if !isArray {
		n.setErr(fmt.Errorf("websrv: field %s is not an array", field.Name))
		return nil, false
	}
	if propSchema.Items == nil {
		propSchema.Items = schemaForType(elemType.Elem())
	}
	return propSchema.Items, true
}

func (n *schemaNode) buildArray(field reflect.StructField, items *oaspec.Schema, build func(*ObjectSchema)) {
	if build == nil {
		return
	}
	elemType := arrayElemType(field.Type)
	isStruct := elemType != nil && elemType.Kind() == reflect.Struct
	if !isStruct {
		n.setErr(fmt.Errorf("websrv: array element of %s is not a struct", field.Name))
		return
	}
	n.buildObject(items, elemType, build)
}

func (n *schemaNode) mapValues(field reflect.StructField, propSchema *oaspec.Schema) (*oaspec.Schema, bool) {
	elemType := indirectType(field.Type)
	if elemType.Kind() != reflect.Map {
		n.setErr(fmt.Errorf("websrv: field %s is not a map", field.Name))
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

func (n *schemaNode) buildMap(field reflect.StructField, values *oaspec.Schema, build func(*ObjectSchema)) {
	if build == nil {
		return
	}
	elemType := mapElemType(field.Type)
	isStruct := elemType != nil && elemType.Kind() == reflect.Struct
	if !isStruct {
		n.setErr(fmt.Errorf("websrv: map value of %s is not a struct", field.Name))
		return
	}
	n.buildObject(values, elemType, build)
}

func propertyField[T any](node *schemaNode, name string, typ reflect.Type) *FieldSchema[T] {
	ensurePropertyParent(node.schema, name, typ)
	return newFieldSchema[T](node.schema, node.schema.Properties[name], name)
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
