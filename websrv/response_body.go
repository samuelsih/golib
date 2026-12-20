package websrv

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/samuelsih/golib/oaspec"
	"github.com/samuelsih/golib/reflectx"
	"github.com/samuelsih/golib/slicex"
)

func (r *RespSchema) setJSONBody(typ reflect.Type) {
	builder := &responseSchemaBuilder{
		schemas:  r.def.schemas,
		resp:     r,
		building: make(map[reflect.Type]bool),
	}
	result := builder.buildType(typ)
	r.def.content.set("application/json", result.schema)
	r.def.bodyNode = result.node
}

func (r *RespSchema) setContent(mediaType string, schema *oaspec.Schema) {
	r.def.content.set(mediaType, schema)
}

type schemaBuildResult struct {
	schema *oaspec.Schema
	node   *schemaNode
}

type responseSchemaBuilder struct {
	schemas  *responseSchemaRegistry
	resp     *RespSchema
	building map[reflect.Type]bool
}

func (b *responseSchemaBuilder) buildType(t reflect.Type) schemaBuildResult {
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
		schema := newEmptyObjectSchema()
		node := newSchemaNode(
			schema,
			structContext{typ: t, base: reflect.New(t).Elem()},
			b.resp.setErr,
		)
		b.fillStruct(node)
		return schemaBuildResult{schema: schema, node: node}

	default:
		return schemaBuildResult{schema: schemaForType(t)}
	}
}

func (b *responseSchemaBuilder) buildNamedStruct(t reflect.Type) schemaBuildResult {
	if b.building[t] {
		return schemaBuildResult{schema: oaspec.RefSchema("#/components/schemas/" + b.schemas.names[t])}
	}

	if name, ok := b.schemas.names[t]; ok {
		node := newSchemaNode(
			b.schemas.components.Schemas[name],
			structContext{typ: t, base: reflect.New(t).Elem()},
			b.resp.setErr,
		)
		return schemaBuildResult{
			schema: oaspec.RefSchema("#/components/schemas/" + name),
			node:   node,
		}
	}

	name := b.schemas.registerName(t)
	schema := newEmptyObjectSchema()
	b.schemas.components.AddSchema(name, schema)

	basePtr := reflect.New(t)
	node := newSchemaNode(
		schema,
		structContext{typ: t, base: basePtr.Elem()},
		b.resp.setErr,
	)

	b.building[t] = true
	b.fillStruct(node)
	delete(b.building, t)

	if definer, ok := reflect.TypeAssert[ResponseDefiner](basePtr); ok {
		child := newRespSchema()
		child.def.errSink = b.resp.setErr
		child.def.bodyNode = node
		child.def.currentNode = node
		definer.DefineRespSchema(child)
	}
	slices.Sort(node.schema.Required)

	return schemaBuildResult{
		schema: oaspec.RefSchema("#/components/schemas/" + name),
		node:   node,
	}
}

func (b *responseSchemaBuilder) fillStruct(node *schemaNode) {
	reflectx.WalkFields(node.ctx.typ, isFlattenedField, func(field reflect.StructField) {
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
			node.schema.Required = slicex.Union(node.schema.Required, []string{jsonField.Name})
		}
	})
	slices.Sort(node.schema.Required)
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
	_, short, ok := strings.CutLast(path, "/")
	if !ok {
		return path
	}
	return short
}

type responseSchemaRegistry struct {
	components *oaspec.Components
	names      map[reflect.Type]string
}

func newResponseSchemaRegistry(components *oaspec.Components) *responseSchemaRegistry {
	if components == nil {
		doc := oaspec.NewOpenAPI()
		components = &doc.Components
	}
	return &responseSchemaRegistry{
		components: components,
		names:      make(map[reflect.Type]string),
	}
}

func (r *responseSchemaRegistry) registerName(t reflect.Type) string {
	if name, ok := r.names[t]; ok {
		return name
	}

	base := sanitizeSchemaName(t.Name())
	if base == "" {
		base = "Schema"
	}

	candidate := base
	if r.components.Schemas[candidate] != nil {
		pkg := sanitizeSchemaName(packageShortName(t.PkgPath()))
		if pkg != "" {
			candidate = pkg + "_" + base
		}
		for index := 2; r.components.Schemas[candidate] != nil; index++ {
			candidate = fmt.Sprintf("%s_%d", base, index)
		}
	}

	r.names[t] = candidate
	return candidate
}
