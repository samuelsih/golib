package parser

import (
	"go/types"
	"testing"

	"github.com/samuelsih/golib/assert"
)

func TestResponseFuncHeader(t *testing.T) {
	tests := []struct {
		name     string
		property Property
		want     string
	}{
		{
			name:     "null int",
			property: NewProperty("Count", nil, ValueType{kind: KindInt, nullType: "null.Int"}, FieldTag{Type: TagTypeHeader, Value: "count"}),
			want:     `httpx.SetRespHeaderNullInt(w, "count", r.Count)`,
		},
		{
			name:     "null float",
			property: NewProperty("Ratio", nil, ValueType{kind: KindFloat64, nullType: "null.Float"}, FieldTag{Type: TagTypeHeader, Value: "ratio"}),
			want:     `httpx.SetRespHeaderNullFloat64(w, "ratio", r.Ratio)`,
		},
		{
			name:     "null time",
			property: NewProperty("StartAt", nil, ValueType{kind: KindTime, nullType: "null.Time"}, FieldTag{Type: TagTypeHeader, Value: "start_at", TimeFormat: "time.RFC3339"}),
			want:     `httpx.SetRespHeaderNullTime(w, "start_at", r.StartAt, time.RFC3339)`,
		},
		{
			name:     "null uint16",
			property: NewProperty("Count", nil, ValueType{kind: KindUint16, nullType: "null.Value[uint16]"}, FieldTag{Type: TagTypeHeader, Value: "count"}),
			want:     `httpx.SetRespHeaderNullUint16(w, "count", r.Count)`,
		},
		{
			name:     "uint16",
			property: NewProperty("Count", types.Typ[types.Uint16], ValueType{kind: KindUint16}, FieldTag{Type: TagTypeHeader, Value: "count"}),
			want:     `httpx.SetRespHeaderUint16(w, "count", r.Count)`,
		},
		{
			name:     "null pointer",
			property: NewProperty("Count", nil, ValueType{kind: KindInt, pointer: true, nullType: "null.Int"}, FieldTag{Type: TagTypeHeader, Value: "count"}),
			want:     "if r.Count != nil {\n\thttpx.SetRespHeaderNullInt(w, \"count\", *r.Count)\n}",
		},
		{
			name:     "unsupported null",
			property: NewProperty("Bad", nil, ValueType{kind: KindOther, nullType: "null.Byte"}, FieldTag{Type: TagTypeHeader, Value: "bad"}),
			want:     `// websrv: unsupported type null.Byte for Bad`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.property.ResponseFunc().String(), test.want)
		})
	}
}

func TestResponseFuncCookieNullUnsupported(t *testing.T) {
	property := NewProperty("Session", nil, ValueType{kind: KindString, nullType: "null.String"}, FieldTag{Type: TagTypeCookie, Value: "session"})
	want := `// websrv: null type null.String is not supported for response cookie Session`

	assert.Equal(t, property.ResponseFunc().String(), want)
}
