package oas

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
	assert.NotNil(t, assert.ErrorAsType[*JSONSyntaxError](t, err))
}

func TestDecodeJSONTypeError(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":1}`))
	var got decodeJSONTarget

	err := DecodeJSON(req, &got)
	jsonErr := assert.ErrorAsType[*JSONTypeError](t, err)

	assert.Equal(t, jsonErr.Field, "/name")
}

func TestDecodeJSONTargetError(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{}`))

	err := DecodeJSON(req, decodeJSONTarget{})
	assert.NotNil(t, assert.ErrorAsType[*JSONTargetError](t, err))
}

func TestDecodeJSONMultipleValuesError(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{} {}`))
	var got decodeJSONTarget

	err := DecodeJSON(req, &got)
	assert.NotNil(t, assert.ErrorAsType[*JSONMultipleValuesError](t, err))
}
