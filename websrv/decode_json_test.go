package websrv

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samuelsih/golib/assert"
)

type decodeJSONTarget struct {
	Name string `json:"name"`
}

func TestDecodeJSONEmptyBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(""))
	var got decodeJSONTarget

	err := DecodeJSON(req, &got)
	assert.NoError(t, err)
}

func TestDecodeJSONSyntaxError(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":`))
	var got decodeJSONTarget

	err := DecodeJSON(req, &got)
	assert.NotNil(t, assert.ErrorAsType[JSONSyntaxError](t, err))
}

func TestDecodeJSONTypeError(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":1}`))
	var got decodeJSONTarget

	err := DecodeJSON(req, &got)
	jsonErr := assert.ErrorAsType[JSONTypeError](t, err)

	assert.Equal(t, jsonErr.Field, "/name")
}

func TestDecodeJSONTargetError(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{}`))

	err := DecodeJSON(req, decodeJSONTarget{})
	assert.NotNil(t, assert.ErrorAsType[JSONTargetError](t, err))
}

func TestDecodeJSONMultipleValuesError(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{} {}`))
	var got decodeJSONTarget

	err := DecodeJSON(req, &got)
	assert.NotNil(t, assert.ErrorAsType[JSONMultipleValuesError](t, err))
}

func TestIsDecodeJSONError(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		target func() any
		want   bool
	}{
		{"syntax", `{"name":`, func() any { return &decodeJSONTarget{} }, true},
		{"type", `{"name":1}`, func() any { return &decodeJSONTarget{} }, true},
		{"target", `{}`, func() any { return decodeJSONTarget{} }, true},
		{"multiple", `{} {}`, func() any { return &decodeJSONTarget{} }, true},
		{"empty", ``, func() any { return &decodeJSONTarget{} }, false},
		{"ok", `{"name":"a"}`, func() any { return &decodeJSONTarget{} }, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))

			err := DecodeJSON(req, tt.target())
			assert.Equal(t, IsDecodeJSONError(err), tt.want)
		})
	}
}
