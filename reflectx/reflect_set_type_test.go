package reflectx

import (
	"math"
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/samuelsih/golib/assert"
)

func TestSetValueString(t *testing.T) {
	type namedInt int

	parsedTime, err := time.Parse(time.RFC3339, "2024-01-02T03:04:05Z")
	if err != nil {
		t.Fatalf("parse time: %v", err)
	}

	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatalf("load location: %v", err)
	}

	parsedURL, err := url.Parse("https://example.com/path?q=1")
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}

	intValue := 42
	stringValue := "nested"
	nestedPtr := &stringValue

	tests := []struct {
		name string
		typ  reflect.Type
		raw  string
		want any
	}{
		{name: "string", typ: reflect.TypeFor[string](), raw: "kudaponi", want: "kudaponi"},
		{name: "bool", typ: reflect.TypeFor[bool](), raw: "true", want: true},
		{name: "int", typ: reflect.TypeFor[int](), raw: "-42", want: -42},
		{name: "int8", typ: reflect.TypeFor[int8](), raw: "127", want: int8(127)},
		{name: "int64", typ: reflect.TypeFor[int64](), raw: "9223372036854775807", want: int64(math.MaxInt64)},
		{name: "uint", typ: reflect.TypeFor[uint](), raw: "7", want: uint(7)},
		{name: "uint8", typ: reflect.TypeFor[uint8](), raw: "255", want: uint8(255)},
		{name: "uintptr", typ: reflect.TypeFor[uintptr](), raw: "9", want: uintptr(9)},
		{name: "float32", typ: reflect.TypeFor[float32](), raw: "1.5", want: float32(1.5)},
		{name: "float64", typ: reflect.TypeFor[float64](), raw: "-2.25", want: -2.25},
		{name: "complex64", typ: reflect.TypeFor[complex64](), raw: "1+2i", want: complex64(complex(1, 2))},
		{name: "complex128", typ: reflect.TypeFor[complex128](), raw: "1.5-2.5i", want: complex(1.5, -2.5)},
		{name: "named int", typ: reflect.TypeFor[namedInt](), raw: "42", want: namedInt(42)},
		{name: "duration", typ: reflect.TypeFor[time.Duration](), raw: "5s", want: 5 * time.Second},
		{name: "text unmarshaler", typ: reflect.TypeFor[time.Time](), raw: "2024-01-02T03:04:05Z", want: parsedTime},
		{name: "custom text unmarshaler", typ: reflect.TypeFor[level](), raw: "3", want: level(3)},
		{name: "pointer", typ: reflect.TypeFor[*int](), raw: "42", want: &intValue},
		{name: "pointer chain", typ: reflect.TypeFor[**string](), raw: "nested", want: &nestedPtr},
		{name: "location", typ: reflect.TypeFor[time.Location](), raw: "Asia/Jakarta", want: *location},
		{name: "location pointer", typ: reflect.TypeFor[*time.Location](), raw: "Asia/Jakarta", want: location},
		{name: "url", typ: reflect.TypeFor[url.URL](), raw: "https://example.com/path?q=1", want: *parsedURL},
		{name: "url pointer", typ: reflect.TypeFor[*url.URL](), raw: "https://example.com/path?q=1", want: parsedURL},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := reflect.New(tt.typ).Elem()
			assert.NoError(t, SetValueString(v, tt.raw))
			assert.Equal(t, v.Interface(), tt.want)
		})
	}

	t.Run("interface", func(t *testing.T) {
		var got any = 0
		assert.NoError(t, SetValueString(reflect.ValueOf(&got).Elem(), "42"))
		assert.Equal(t, got, 42)
	})

	t.Run("errors", func(t *testing.T) {
		type hidden struct{ n int }

		tests := []struct {
			name  string
			value reflect.Value
			raw   string
		}{
			{name: "invalid value", value: reflect.Value{}, raw: "x"},
			{name: "unsettable value", value: reflect.ValueOf(0), raw: "1"},
			{name: "unsettable field", value: reflect.ValueOf(&hidden{}).Elem().Field(0), raw: "1"},
			{name: "nil interface", value: reflect.New(reflect.TypeFor[any]()).Elem(), raw: "x"},
			{name: "unsupported slice", value: reflect.New(reflect.TypeFor[[]string]()).Elem(), raw: "x"},
			{name: "unsupported struct", value: reflect.New(reflect.TypeFor[struct{ N int }]()).Elem(), raw: "x"},
			{name: "bool", value: reflect.New(reflect.TypeFor[bool]()).Elem(), raw: "maybe"},
			{name: "int", value: reflect.New(reflect.TypeFor[int]()).Elem(), raw: "1.5"},
			{name: "int8 overflow", value: reflect.New(reflect.TypeFor[int8]()).Elem(), raw: "128"},
			{name: "uint", value: reflect.New(reflect.TypeFor[uint]()).Elem(), raw: "-1"},
			{name: "float", value: reflect.New(reflect.TypeFor[float64]()).Elem(), raw: "nope"},
			{name: "complex", value: reflect.New(reflect.TypeFor[complex128]()).Elem(), raw: "1+xi"},
			{name: "duration", value: reflect.New(reflect.TypeFor[time.Duration]()).Elem(), raw: "5"},
			{name: "text unmarshaler", value: reflect.New(reflect.TypeFor[time.Time]()).Elem(), raw: "not-a-time"},
			{name: "location", value: reflect.New(reflect.TypeFor[*time.Location]()).Elem(), raw: "Nowhere/Nothing"},
			{name: "url", value: reflect.New(reflect.TypeFor[*url.URL]()).Elem(), raw: "://bad"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				assert.NotNil(t, SetValueString(tt.value, tt.raw))
			})
		}
	})
}

func TestSetValue(t *testing.T) {
	type namedInt int
	type namedBytes []byte

	t.Run("string delegates to parser", func(t *testing.T) {
		var got int
		assert.NoError(t, SetValue(reflect.ValueOf(&got).Elem(), "42"))
		assert.Equal(t, got, 42)
	})

	t.Run("byte slice from string", func(t *testing.T) {
		var got []byte
		assert.NoError(t, SetValue(reflect.ValueOf(&got).Elem(), "something"))
		assert.Equal(t, got, []byte("something"))
	})

	t.Run("named byte slice from string", func(t *testing.T) {
		var got namedBytes
		assert.NoError(t, SetValue(reflect.ValueOf(&got).Elem(), "something"))
		assert.Equal(t, got, namedBytes("something"))
	})

	t.Run("byte slice pointer from string", func(t *testing.T) {
		var got *[]byte
		assert.NoError(t, SetValue(reflect.ValueOf(&got).Elem(), "something"))
		assert.NotNil(t, got)
		assert.Equal(t, *got, []byte("something"))
	})

	t.Run("assignable", func(t *testing.T) {
		var got int
		assert.NoError(t, SetValue(reflect.ValueOf(&got).Elem(), 42))
		assert.Equal(t, got, 42)
	})

	t.Run("byte slice", func(t *testing.T) {
		var got []byte
		assert.NoError(t, SetValue(reflect.ValueOf(&got).Elem(), []byte("something")))
		assert.Equal(t, got, []byte("something"))
	})

	t.Run("bool", func(t *testing.T) {
		var got bool
		assert.NoError(t, SetValue(reflect.ValueOf(&got).Elem(), true))
		assert.True(t, got)
	})

	t.Run("convertible", func(t *testing.T) {
		var got namedInt
		assert.NoError(t, SetValue(reflect.ValueOf(&got).Elem(), int64(42)))
		assert.Equal(t, got, namedInt(42))
	})

	t.Run("pointer", func(t *testing.T) {
		var got *int
		assert.NoError(t, SetValue(reflect.ValueOf(&got).Elem(), 42))
		assert.NotNil(t, got)
		assert.Equal(t, *got, 42)
	})

	t.Run("pointer assignable", func(t *testing.T) {
		want := 42
		var got *int
		assert.NoError(t, SetValue(reflect.ValueOf(&got).Elem(), &want))
		assert.Equal(t, got, &want)
	})

	t.Run("interface", func(t *testing.T) {
		var got any
		assert.NoError(t, SetValue(reflect.ValueOf(&got).Elem(), 42))
		assert.Equal(t, got, 42)
	})

	t.Run("nil interface", func(t *testing.T) {
		var got any = 42
		assert.NoError(t, SetValue[any](reflect.ValueOf(&got).Elem(), nil))
		assert.Nil(t, got)
	})

	t.Run("wrong type", func(t *testing.T) {
		var got bool
		assert.NotNil(t, SetValue(reflect.ValueOf(&got).Elem(), 1))
	})

	t.Run("invalid value", func(t *testing.T) {
		assert.NotNil(t, SetValue(reflect.Value{}, 42))
	})

	t.Run("unsettable", func(t *testing.T) {
		assert.NotNil(t, SetValue(reflect.ValueOf(0), 42))
	})
}
