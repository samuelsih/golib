package reflectx

import (
	"math"
	"net/url"
	"reflect"
	"strconv"
	"testing"
	"time"
	"unsafe"

	"github.com/samuelsih/golib/assert"
)

// level is a custom primitive type that parses itself with encoding.TextUnmarshaler.
type level int

func (l *level) UnmarshalText(text []byte) error {
	n, err := strconv.Atoi(string(text))
	if err != nil {
		return err
	}

	*l = level(n)

	return nil
}

func TestIsEmptyValue(t *testing.T) {
	var (
		nilPtr      *int
		nilMap      map[string]int
		nilSlice    []int
		nilChan     chan int
		nilFunc     func()
		nilIface    any
		filledIface any = "kudaponi"
	)

	tests := []struct {
		name  string
		value reflect.Value
		want  bool
	}{
		{name: "invalid value", value: reflect.Value{}, want: true},

		{name: "empty array", value: reflect.ValueOf([0]int{}), want: true},
		{name: "zero-valued array", value: reflect.ValueOf([2]int{}), want: false},

		{name: "nil map", value: reflect.ValueOf(nilMap), want: true},
		{name: "empty map", value: reflect.ValueOf(map[string]int{}), want: true},
		{name: "non-empty map", value: reflect.ValueOf(map[string]int{"kudaponi": 1}), want: false},

		{name: "nil slice", value: reflect.ValueOf(nilSlice), want: true},
		{name: "empty slice", value: reflect.ValueOf([]int{}), want: true},
		{name: "non-empty slice", value: reflect.ValueOf([]int{1}), want: false},

		{name: "empty string", value: reflect.ValueOf(""), want: true},
		{name: "non-empty string", value: reflect.ValueOf("kudaponi"), want: false},

		{name: "false bool", value: reflect.ValueOf(false), want: true},
		{name: "true bool", value: reflect.ValueOf(true), want: false},

		{name: "zero int", value: reflect.ValueOf(int(0)), want: true},
		{name: "non-zero int", value: reflect.ValueOf(int(42)), want: false},
		{name: "negative int", value: reflect.ValueOf(int(-1)), want: false},
		{name: "zero int32", value: reflect.ValueOf(int32(0)), want: true},
		{name: "non-zero int32", value: reflect.ValueOf(int32(1)), want: false},

		{name: "zero uint", value: reflect.ValueOf(uint(0)), want: true},
		{name: "non-zero uint", value: reflect.ValueOf(uint(1)), want: false},
		{name: "zero uint64", value: reflect.ValueOf(uint64(0)), want: true},
		{name: "zero uintptr", value: reflect.ValueOf(uintptr(0)), want: true},
		{name: "non-zero uintptr", value: reflect.ValueOf(uintptr(1)), want: false},

		{name: "zero float32", value: reflect.ValueOf(float32(0)), want: true},
		{name: "zero float64", value: reflect.ValueOf(float64(0)), want: true},
		{name: "negative zero float64", value: reflect.ValueOf(math.Copysign(0, -1)), want: true},
		{name: "non-zero float64", value: reflect.ValueOf(1.5), want: false},

		{name: "nil interface", value: reflect.ValueOf(&nilIface).Elem(), want: true},
		{name: "non-nil interface", value: reflect.ValueOf(&filledIface).Elem(), want: false},

		{name: "nil pointer", value: reflect.ValueOf(nilPtr), want: true},
		{name: "non-nil pointer", value: reflect.ValueOf(new(int)), want: false},

		{name: "nil chan", value: reflect.ValueOf(nilChan), want: true},
		{name: "non-nil chan", value: reflect.ValueOf(make(chan int)), want: false},

		{name: "nil func", value: reflect.ValueOf(nilFunc), want: true},
		{name: "non-nil func", value: reflect.ValueOf(func() {}), want: false},

		{name: "zero struct", value: reflect.ValueOf(struct{}{}), want: true},
		{name: "non-zero struct", value: reflect.ValueOf(struct{ Name string }{Name: "mario"}), want: false},
		{name: "zero complex", value: reflect.ValueOf(complex(0, 0)), want: true},
		{name: "non-zero complex", value: reflect.ValueOf(complex(1, 0)), want: false},

		{name: "nil unsafe pointer", value: reflect.ValueOf(unsafe.Pointer(nil)), want: true},
		{name: "non-nil unsafe pointer", value: reflect.ValueOf(unsafe.Pointer(new(int))), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, IsEmptyValue(tt.value), tt.want)
		})
	}
}

func TestGetTagValueAs(t *testing.T) {
	type tagged struct {
		Int      int            `env:"42"`
		Uint     uint           `env:"7"`
		Float    float64        `env:"1.5"`
		Complex  complex128     `env:"1+2i"`
		Bool     bool           `env:"true"`
		Str      string         `env:"kudaponi"`
		Level    level          `env:"3"`
		BadInt   int            `env:"not-a-number"`
		BadBool  bool           `env:"not-a-bool"`
		Slice    []string       `env:"a,b"`
		Time     time.Time      `env:"2024-01-02T03:04:05Z"`
		BadTime  time.Time      `env:"not-a-time"`
		Duration time.Duration  `env:"5s"`
		Location *time.Location `env:"Asia/Jakarta"`
		URL      *url.URL       `env:"https://example.com/path?q=1"`
		NoTag    int
		Empty    int `env:""`
	}

	field := func(t *testing.T, name string) reflect.StructField {
		t.Helper()

		sf, ok := reflect.TypeFor[tagged]().FieldByName(name)
		if !ok {
			t.Fatalf("field %q not found", name)
		}

		return sf
	}

	t.Run("string", func(t *testing.T) {
		assert.Equal(t, tagValue[string](field(t, "Str"), "env"), "kudaponi")
	})

	t.Run("int", func(t *testing.T) {
		assert.Equal(t, tagValue[int](field(t, "Int"), "env"), 42)
	})

	t.Run("uint", func(t *testing.T) {
		assert.Equal(t, tagValue[uint](field(t, "Uint"), "env"), uint(7))
	})

	t.Run("float", func(t *testing.T) {
		assert.Equal(t, tagValue[float64](field(t, "Float"), "env"), 1.5)
	})

	t.Run("complex", func(t *testing.T) {
		assert.Equal(t, tagValue[complex128](field(t, "Complex"), "env"), complex(1, 2))
	})

	t.Run("bool", func(t *testing.T) {
		assert.Equal(t, tagValue[bool](field(t, "Bool"), "env"), true)
	})

	t.Run("custom type via text unmarshaler", func(t *testing.T) {
		assert.Equal(t, tagValue[level](field(t, "Level"), "env"), level(3))
	})

	t.Run("time.Duration", func(t *testing.T) {
		assert.Equal(t, tagValue[time.Duration](field(t, "Duration"), "env"), 5*time.Second)
	})

	t.Run("time.Location", func(t *testing.T) {
		want, err := time.LoadLocation("Asia/Jakarta")
		if err != nil {
			t.Fatalf("load location: %v", err)
		}

		got := tagValue[*time.Location](field(t, "Location"), "env")
		if got == nil {
			t.Fatal("got nil location")
		}

		assert.Equal(t, got.String(), want.String())
	})

	t.Run("url.URL", func(t *testing.T) {
		want, err := url.Parse("https://example.com/path?q=1")
		if err != nil {
			t.Fatalf("parse url: %v", err)
		}

		assert.Equal(t, tagValue[*url.URL](field(t, "URL"), "env"), want)
	})

	t.Run("text unmarshaler", func(t *testing.T) {
		want := time.Date(2024, time.January, 2, 3, 4, 5, 0, time.UTC)
		assert.Equal(t, tagValue[time.Time](field(t, "Time"), "env"), want)
	})

	t.Run("unparseable text unmarshaler", func(t *testing.T) {
		assert.Equal(t, tagValue[time.Time](field(t, "BadTime"), "env"), time.Time{})
	})

	t.Run("missing key", func(t *testing.T) {
		assert.Equal(t, tagValue[int](field(t, "Int"), "json"), 0)
	})

	t.Run("unparseable int", func(t *testing.T) {
		assert.Equal(t, tagValue[int](field(t, "BadInt"), "env"), 0)
	})

	t.Run("unparseable bool", func(t *testing.T) {
		assert.Equal(t, tagValue[bool](field(t, "BadBool"), "env"), false)
	})

	t.Run("unsupported kind", func(t *testing.T) {
		assert.Equal(t, tagValue[[]string](field(t, "Slice"), "env"), nil)
	})

	t.Run("empty tag value", func(t *testing.T) {
		assert.Equal(t, tagValue[int](field(t, "Empty"), "env"), 0)
	})

	t.Run("field without tags", func(t *testing.T) {
		assert.Equal(t, tagValue[string](field(t, "NoTag"), "env"), "")
	})
}

func TestWalkStruct(t *testing.T) {
	collect := func(typ reflect.Type) []string {
		var got []string
		WalkStruct(typ, func(sf reflect.StructField) {
			got = append(got, sf.Name)
		})
		return got
	}

	type (
		inner struct{ X int }
		outer struct {
			Inner inner
			Name  string
		}
		leaf struct{ L int }
		pair struct {
			First  leaf
			Second leaf
		}
		node struct {
			Value int
			Next  *node
		}
	)

	tests := []struct {
		name string
		typ  reflect.Type
		want []string
	}{
		{name: "flat", typ: reflect.TypeFor[struct {
			B string
			C int
		}](), want: []string{"B", "C"}},
		{name: "pointer to struct", typ: reflect.TypeFor[*struct {
			B string
			C int
		}](), want: []string{"B", "C"}},
		{name: "nested", typ: reflect.TypeFor[outer](), want: []string{"Inner", "X", "Name"}},
		{name: "same type twice", typ: reflect.TypeFor[pair](), want: []string{"First", "L", "Second", "L"}},
		{name: "recursive", typ: reflect.TypeFor[node](), want: []string{"Value", "Next"}},
		{name: "non-struct", typ: reflect.TypeFor[int](), want: nil},
		{name: "pointer to non-struct", typ: reflect.TypeFor[*int](), want: nil},
		{name: "nil type", typ: nil, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, collect(tt.typ), tt.want)
		})
	}

	WalkStruct(reflect.TypeFor[struct{ B string }](), nil)
	WalkStruct(nil, nil)
}

func TestIndirect(t *testing.T) {
	assert.Equal(t, Indirect(reflect.TypeFor[int]()), reflect.TypeFor[int]())
	assert.Equal(t, Indirect(reflect.TypeFor[*int]()), reflect.TypeFor[int]())
	assert.Equal(t, Indirect(reflect.TypeFor[***int]()), reflect.TypeFor[int]())
	assert.Nil(t, Indirect(nil))
}

func TestIndirectValue(t *testing.T) {
	n := 42
	ptr := &n
	ptrPtr := &ptr
	nilPtr := (*int)(nil)

	tests := []struct {
		name  string
		value reflect.Value
		want  int
		ok    bool
	}{
		{name: "value", value: reflect.ValueOf(n), want: n, ok: true},
		{name: "pointer", value: reflect.ValueOf(ptr), want: n, ok: true},
		{name: "double pointer", value: reflect.ValueOf(ptrPtr), want: n, ok: true},
		{name: "nil pointer", value: reflect.ValueOf(nilPtr), ok: false},
		{name: "invalid", value: reflect.Value{}, ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := IndirectValue(tt.value)
			assert.Equal(t, ok, tt.ok)

			if !ok {
				assert.False(t, got.IsValid())
				return
			}

			assert.Equal(t, got.Interface(), tt.want)
		})
	}
}

func TestIsByteSlices(t *testing.T) {
	type blob []byte

	var nilBytes []byte

	tests := []struct {
		name  string
		value reflect.Value
		want  bool
	}{
		{name: "bytes", value: reflect.ValueOf([]byte("abc")), want: true},
		{name: "nil bytes", value: reflect.ValueOf(nilBytes), want: true},
		{name: "named bytes", value: reflect.ValueOf(blob("abc")), want: true},
		{name: "pointer to bytes", value: reflect.ValueOf(&[]byte{}), want: true},
		{name: "pointer to named bytes", value: reflect.ValueOf(&blob{}), want: true},
		{name: "double pointer to bytes", value: reflect.ValueOf(new(*[]byte)), want: true},
		{name: "nil pointer to bytes", value: reflect.ValueOf((*[]byte)(nil)), want: true},
		{name: "byte slice slice", value: reflect.ValueOf([][]byte{}), want: false},
		{name: "int slice", value: reflect.ValueOf([]int{}), want: false},
		{name: "byte array", value: reflect.ValueOf([3]byte{}), want: false},
		{name: "string", value: reflect.ValueOf("abc"), want: false},
		{name: "invalid", value: reflect.Value{}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, IsByteSlices(tt.value), tt.want)
		})
	}
}

func TestIndirectValueAlloc(t *testing.T) {
	t.Run("allocates nil pointer", func(t *testing.T) {
		var p *int

		got, ok := IndirectValueAlloc(reflect.ValueOf(&p).Elem())
		assert.True(t, ok)
		assert.Equal(t, got.Kind(), reflect.Int)
		assert.True(t, got.CanSet())

		got.SetInt(7)
		assert.Equal(t, *p, 7)
	})

	t.Run("allocates inner nil pointer", func(t *testing.T) {
		var inner *int
		outer := &inner

		got, ok := IndirectValueAlloc(reflect.ValueOf(outer).Elem())
		assert.True(t, ok)
		assert.Equal(t, got.Kind(), reflect.Int)
		assert.True(t, inner != nil)
	})

	t.Run("nil not settable", func(t *testing.T) {
		var p *int

		got, ok := IndirectValueAlloc(reflect.ValueOf(p))
		assert.False(t, ok)
		assert.False(t, got.IsValid())
	})

	t.Run("non pointer", func(t *testing.T) {
		got, ok := IndirectValueAlloc(reflect.ValueOf(42))
		assert.True(t, ok)
		assert.Equal(t, got.Interface(), 42)
	})

	t.Run("invalid", func(t *testing.T) {
		got, ok := IndirectValueAlloc(reflect.Value{})
		assert.False(t, ok)
		assert.False(t, got.IsValid())
	})
}

func TestStructValue(t *testing.T) {
	type user struct{ Name string }

	u := user{Name: "ada"}
	ptr := &u
	nilPtr := (*user)(nil)

	tests := []struct {
		name  string
		input any
		want  any
		ok    bool
	}{
		{name: "struct", input: u, want: u, ok: true},
		{name: "pointer", input: ptr, want: u, ok: true},
		{name: "nil pointer", input: nilPtr, ok: false},
		{name: "non struct", input: 42, ok: false},
		{name: "nil", input: nil, ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := StructValue(tt.input)
			assert.Equal(t, ok, tt.ok)

			if !ok {
				assert.False(t, got.IsValid())
				return
			}

			assert.Equal(t, got.Interface(), tt.want)
		})
	}
}

func TestJSONFieldOf(t *testing.T) {
	type tagged struct {
		Named    string `json:"named"`
		Omit     string `json:"omit,omitempty"`
		Zero     string `json:"zero,omitzero"`
		Stringy  string `json:"stringy,string,omitempty"`
		Skipped  string `json:"-"`
		Untagged string
		Fallback string `json:",omitempty"`
	}

	tests := []struct {
		name  string
		field string
		want  JSONField
	}{
		{name: "named", field: "Named", want: JSONField{Name: "named"}},
		{name: "omitempty", field: "Omit", want: JSONField{Name: "omit", Omit: true}},
		{name: "omitzero", field: "Zero", want: JSONField{Name: "zero", Omit: true}},
		{name: "string option", field: "Stringy", want: JSONField{Name: "stringy", Omit: true}},
		{name: "skipped", field: "Skipped", want: JSONField{Skip: true}},
		{name: "untagged", field: "Untagged", want: JSONField{Name: "Untagged"}},
		{name: "empty name", field: "Fallback", want: JSONField{Name: "Fallback", Omit: true}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sf, ok := reflect.TypeFor[tagged]().FieldByName(tt.field)
			if !ok {
				t.Fatalf("field %q not found", tt.field)
			}

			assert.Equal(t, JSONFieldOf(sf), tt.want)
		})
	}
}

func TestWalkFields(t *testing.T) {
	var flattenAnonymous = func(sf reflect.StructField) bool { return sf.Anonymous }

	collect := func(typ reflect.Type, flatten func(reflect.StructField) bool) []string {
		var got []string
		WalkFields(typ, flatten, func(sf reflect.StructField) {
			got = append(got, sf.Name)
		})

		return got
	}

	type (
		skip struct {
			Hidden int
			secret int
		}
		leaf   struct{ X int }
		offset struct{ leaf }
		branch struct {
			leaf
			offset
		}
		tree struct {
			*tree
			V int
		}
		unexported struct {
			leaf
			hidden leaf
		}
	)

	tests := []struct {
		name    string
		typ     reflect.Type
		flatten func(reflect.StructField) bool
		want    []string
	}{
		{name: "flat", typ: reflect.TypeFor[struct {
			B string
			C int
		}](), want: []string{"B", "C"}},
		{name: "pointer", typ: reflect.TypeFor[*struct {
			B string
		}](), want: []string{"B"}},
		{name: "embedded flattened", typ: reflect.TypeFor[branch](), flatten: flattenAnonymous, want: []string{"X", "X"}},
		{name: "embedded kept", typ: reflect.TypeFor[branch](), want: []string{"leaf", "offset"}},
		{name: "unexported field skipped", typ: reflect.TypeFor[skip](), want: []string{"Hidden"}},
		{name: "unexported embedded walked", typ: reflect.TypeFor[unexported](), flatten: flattenAnonymous, want: []string{"X"}},
		{name: "recursive", typ: reflect.TypeFor[tree](), flatten: flattenAnonymous, want: []string{"V"}},
		{name: "non-struct", typ: reflect.TypeFor[int](), want: nil},
		{name: "nil type", typ: nil, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, collect(tt.typ, tt.flatten), tt.want)
		})
	}

	WalkFields(reflect.TypeFor[struct{ B string }](), nil, nil)
}

func tagValue[T any](sf reflect.StructField, key string) T {
	value, _ := GetTagValueAs[T](sf, key)

	return value
}

func TestAllTags(t *testing.T) {
	type tagged struct {
		Full    string `json:"full" path:"id" description:"User id" required:"true"`
		Spaced  string `query:"q" description:"a b c"`
		Escaped string `description:"say \"hi\"" json:"escaped"`
		NoTag   string
		Empty   string    `json:""`
		Time    time.Time `json:"at" time:"unix"`
	}

	field := func(t *testing.T, name string) reflect.StructField {
		t.Helper()

		sf, ok := reflect.TypeFor[tagged]().FieldByName(name)
		if !ok {
			t.Fatalf("field %q not found", name)
		}

		return sf
	}

	tests := []struct {
		name  string
		field string
		want  []string
	}{
		{name: "multiple", field: "Full", want: []string{"json", "path", "description", "required"}},
		{name: "spaces in value", field: "Spaced", want: []string{"query", "description"}},
		{name: "escaped quote", field: "Escaped", want: []string{"description", "json"}},
		{name: "no tag", field: "NoTag"},
		{name: "empty value", field: "Empty", want: []string{"json"}},
		{name: "custom key", field: "Time", want: []string{"json", "time"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, AllTags(field(t, tt.field)), tt.want)
		})
	}

	t.Run("duplicate key", func(t *testing.T) {
		assert.Equal(t, AllTags(reflect.StructField{Tag: `json:"a" json:"b" fill:"c"`}), []string{"json", "fill"})
	})

	t.Run("malformed stops", func(t *testing.T) {
		assert.Equal(t, AllTags(reflect.StructField{Tag: `json:"broken" malformed`}), []string{"json"})
	})
}

func TestGetTagValueAsPresence(t *testing.T) {
	type tagged struct {
		Count int `env:"42"`
		Bad   int `env:"nope"`
	}

	field := func(t *testing.T, name string) reflect.StructField {
		t.Helper()

		sf, ok := reflect.TypeFor[tagged]().FieldByName(name)
		if !ok {
			t.Fatalf("field %q not found", name)
		}

		return sf
	}

	t.Run("present", func(t *testing.T) {
		got, ok := GetTagValueAs[int](field(t, "Count"), "env")
		assert.True(t, ok)
		assert.Equal(t, got, 42)
	})

	t.Run("missing", func(t *testing.T) {
		got, ok := GetTagValueAs[int](field(t, "Count"), "json")
		assert.False(t, ok)
		assert.Equal(t, got, 0)
	})

	t.Run("unparseable", func(t *testing.T) {
		got, ok := GetTagValueAs[int](field(t, "Bad"), "env")
		assert.True(t, ok)
		assert.Equal(t, got, 0)
	})
}
