package oas

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samuelsih/golib/assert"
)

type decodeRequest struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
	User struct {
		Name string `json:"name"`
	} `json:"user"`
}

func TestDecodeJSON(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		want    decodeRequest
		wantErr string
		check   func(t *testing.T, err error)
	}{
		{
			name: "valid",
			body: `{"name":"alice","age":30}`,
			want: decodeRequest{Name: "alice", Age: 30},
		},
		{
			name:    "empty",
			body:    "",
			wantErr: "body must not be empty",
			check: func(t *testing.T, err error) {
				jsonErr := assert.ErrorAsType[*JSONEmptyError](t, err)
				if jsonErr == nil {
					return
				}

				assert.ErrorIs(t, err, io.EOF)
			},
		},
		{
			name:    "whitespace",
			body:    " \n\t",
			wantErr: "body must not be empty",
			check: func(t *testing.T, err error) {
				assert.NotNil(t, assert.ErrorAsType[*JSONEmptyError](t, err))
			},
		},
		{
			name:    "truncated",
			body:    `{"name":`,
			wantErr: "body contains badly-formed JSON (at character 9)",
			check: func(t *testing.T, err error) {
				jsonErr := assert.ErrorAsType[*JSONSyntaxError](t, err)
				if jsonErr == nil {
					return
				}

				assert.Equal(t, jsonErr.Offset, int64(9))
				assert.ErrorAsType[*jsontext.SyntacticError](t, err)
			},
		},
		{
			name:    "malformed",
			body:    `{"name":}`,
			wantErr: "body contains badly-formed JSON (at character 9)",
			check: func(t *testing.T, err error) {
				jsonErr := assert.ErrorAsType[*JSONSyntaxError](t, err)
				if jsonErr == nil {
					return
				}

				assert.Equal(t, jsonErr.Offset, int64(9))
				assert.ErrorAsType[*jsontext.SyntacticError](t, err)
			},
		},
		{
			name:    "incorrect field type",
			body:    `{"name":1}`,
			wantErr: `body contains incorrect JSON type for field "/name"`,
			check: func(t *testing.T, err error) {
				jsonErr := assert.ErrorAsType[*JSONTypeError](t, err)
				if jsonErr == nil {
					return
				}

				assert.Equal(t, jsonErr.Field, "/name")
				assert.ErrorAsType[*json.SemanticError](t, err)
			},
		},
		{
			name:    "incorrect nested field type",
			body:    `{"user":{"name":1}}`,
			wantErr: `body contains incorrect JSON type for field "/user/name"`,
			check: func(t *testing.T, err error) {
				jsonErr := assert.ErrorAsType[*JSONTypeError](t, err)
				if jsonErr == nil {
					return
				}

				assert.Equal(t, jsonErr.Field, "/user/name")
				assert.ErrorAsType[*json.SemanticError](t, err)
			},
		},
		{
			name:    "incorrect top-level type",
			body:    `"alice"`,
			wantErr: "body contains incorrect JSON type (at character 1)",
			check: func(t *testing.T, err error) {
				jsonErr := assert.ErrorAsType[*JSONTypeError](t, err)
				if jsonErr == nil {
					return
				}

				assert.Equal(t, jsonErr.Field, "")
				assert.Equal(t, jsonErr.Offset, int64(1))
				assert.ErrorAsType[*json.SemanticError](t, err)
			},
		},
		{
			name:    "multiple values",
			body:    `{} {}`,
			wantErr: "body must only contain a single JSON value",
			check: func(t *testing.T, err error) {
				assert.NotNil(t, assert.ErrorAsType[*JSONMultipleValuesError](t, err))
			},
		},
		{
			name:    "trailing garbage",
			body:    `{} x`,
			wantErr: "body must only contain a single JSON value",
			check: func(t *testing.T, err error) {
				assert.NotNil(t, assert.ErrorAsType[*JSONMultipleValuesError](t, err))
				assert.ErrorAsType[*jsontext.SyntacticError](t, err)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			var got decodeRequest

			err := DecodeJSON(req, &got)
			if tt.wantErr != "" {
				assert.NotNil(t, err)
				assert.Equal(t, err.Error(), tt.wantErr)
				tt.check(t, err)
				return
			}

			assert.NoError(t, err)
			assert.Equal(t, got, tt.want)
		})
	}
}

func TestDecodeJSONInvalidTarget(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{}`))

	err := DecodeJSON(req, struct{}{})
	jsonErr := assert.ErrorAsType[*JSONTargetError](t, err)

	assert.NotNil(t, jsonErr.Err)
	assert.ErrorAsType[*json.SemanticError](t, err)
}
