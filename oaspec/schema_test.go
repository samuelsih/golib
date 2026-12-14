package oaspec

import (
	"regexp"
	"testing"

	"github.com/guregu/null/v6"
)

func TestSchema(t *testing.T) {
	g := NewCaseGroup("Schema")

	g.It("empty", `{}`, Schema{})

	g.It("integer", `{"type":"integer","format":"int32"}`, Integer())
	g.It("long", `{"type":"integer","format":"int64"}`, Long())
	g.It("float", `{"type":"number","format":"float"}`, Float())
	g.It("double", `{"type":"number","format":"double"}`, Double())
	g.It(
		"string",
		`{"title":"title","type":"string","description":"desc"}`,
		String().WithTitle("title").WithDesc("desc"),
	)
	g.It("byte", `{"type":"string","format":"byte"}`, Byte())
	g.It("binary", `{"type":"string","format":"binary"}`, Binary())
	g.It("date", `{"type":"string","format":"date"}`, Date())
	g.It("date-time", `{"type":"string","format":"date-time"}`, DateTime())
	g.It("password", `{"type":"string","format":"password"}`, Password())
	g.It("boolean", `{"type":"boolean"}`, Boolean())
	g.It("array", `{"type":"array","items":{"type":"string"}}`, ItemsOf(String()))
	g.It("object",
		`{"type":"object","properties":{"key1":{"type":"string"},"key2":{"type":"string"}},"required":["key1"]}`,
		ObjectOf(
			Props{
				"key1": String(),
				"key2": String(),
			},
			"key1",
		))

	g.It("object with additional",
		`{"type":"object","additionalProperties":{"type":"string"}}`,
		MapOf(String()),
	)

	g.It("object with additional and pror",
		`{"type":"object","additionalProperties":{"type":"string"},"propertyNames":{"type":"string"}}`,
		KeyValueOf(String(), String()),
	)

	g.It("anyOf", `{"anyOf":[{"type":"string"},{"type":"boolean"}]}`, AnyOf(
		String(),
		Boolean(),
	))

	g.It("oneOf", `{"oneOf":[{"type":"string"},{"type":"boolean"}]}`, OneOf(
		String(),
		Boolean(),
	))

	g.It("allOf", `{"allOf":[{"type":"string"},{"type":"boolean"}]}`, AllOf(
		String(),
		Boolean(),
	))

	g.It("not", `{"not":{"type":"string"}}`, Not(String()))

	validation := &SchemaValidation{
		MultipleOf:       null.FloatFrom(2.0),
		Maximum:          null.FloatFrom(10.0),
		ExclusiveMaximum: ExclusiveBool(true),
		Minimum:          null.FloatFrom(1.0),
		ExclusiveMinimum: ExclusiveBool(true),

		MaxLength: null.ValueFrom(uint64(10)),
		MinLength: null.ValueFrom(uint64(0)),
		Pattern:   regexp.MustCompile("/+d/").String(),

		MaxItems:    null.ValueFrom(uint64(10)),
		MinItems:    null.ValueFrom(uint64(1)),
		UniqueItems: true,

		MaxProperties: null.ValueFrom(uint64(10)),
		MinProperties: null.ValueFrom(uint64(1)),
		Required:      []string{"key"},

		Enum: []any{"1", "2", "3"},
	}

	g.It(
		"with string validation",
		`{"type":"string","maxLength":10,"minLength":0,"pattern":"/+d/","enum":["1","2","3"]}`,
		String().WithValidation(validation),
	)

	g.It(
		"with integer validation",
		`{"type":"integer","format":"int32","multipleOf":2,"maximum":10,"exclusiveMaximum":true,"minimum":1,"exclusiveMinimum":true,"enum":["1","2","3"]}`,
		Integer().WithValidation(validation),
	)

	g.It(
		"with number validation",
		`{"type":"number","format":"float","multipleOf":2,"maximum":10,"exclusiveMaximum":true,"minimum":1,"exclusiveMinimum":true,"enum":["1","2","3"]}`,
		Float().WithValidation(validation),
	)

	g.It(
		"with array validation",
		`{"type":"array","items":{"type":"string"},"maxItems":10,"minItems":1,"uniqueItems":true,"enum":["1","2","3"]}`,
		ItemsOf(String()).WithValidation(validation),
	)

	g.It(
		"zero value constraint",
		`{"type":"array","items":{"type":"string"},"maxItems":0}`,
		ItemsOf(String()).WithValidation(&SchemaValidation{MaxItems: null.ValueFrom(uint64(0))}),
	)

	g.It("object",
		`{"type":"object","properties":{"key1":{"type":"string"},"key2":{"type":"string"}},"maxProperties":10,"minProperties":1,"required":["key"],"enum":["1","2","3"]}`,
		ObjectOf(
			Props{
				"key1": String(),
				"key2": String(),
			},
			"key1",
		).WithValidation(validation),
	)

	g.Run(t)
}
