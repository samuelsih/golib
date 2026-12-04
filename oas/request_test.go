package oas

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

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

func TestNumericParams(t *testing.T) {
	t.Run("types", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/?float32=1.25&float64=2.5&uint=128&uint32=32&uint64=64", nil)

		f32, err := QueryParamFloat32(req, "float32")
		assert.NoError(t, err)
		assert.Equal(t, f32, float32(1.25))

		f64, err := QueryParamFloat64(req, "float64")
		assert.NoError(t, err)
		assert.Equal(t, f64, 2.5)

		u, err := QueryParamUint(req, "uint")
		assert.NoError(t, err)
		assert.Equal(t, u, uint(128))

		u32, err := QueryParamUint32(req, "uint32")
		assert.NoError(t, err)
		assert.Equal(t, u32, uint32(32))

		u64, err := QueryParamUint64(req, "uint64")
		assert.NoError(t, err)
		assert.Equal(t, u64, uint64(64))
	})

	t.Run("sources", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.SetPathValue("value", "12")

		got, err := PathValueFloat32(req, "value")
		assert.NoError(t, err)
		assert.Equal(t, got, float32(12))

		u, err := PathValueUint(req, "value")
		assert.NoError(t, err)
		assert.Equal(t, u, uint(12))

		req = httptest.NewRequest(http.MethodPost, "/", strings.NewReader("value=12"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		got, err = FormValueFloat32(req, "value")
		assert.NoError(t, err)
		assert.Equal(t, got, float32(12))

		req = httptest.NewRequest(http.MethodGet, "/", nil)
		req.AddCookie(&http.Cookie{Name: "value", Value: "12"})

		got, err = CookieFloat32(req, "value")
		assert.NoError(t, err)
		assert.Equal(t, got, float32(12))

		req = httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("X-Value", "12")

		got, err = GetReqHeaderFloat32(req, "X-Value")
		assert.NoError(t, err)
		assert.Equal(t, got, float32(12))
	})

	t.Run("headers", func(t *testing.T) {
		w := httptest.NewRecorder()
		SetRespHeaderFloat32(w, "float32", 1.25)
		SetRespHeaderFloat64(w, "float64", 2.5)
		SetRespHeaderUint(w, "uint", 128)
		SetRespHeaderUint32(w, "uint32", 32)
		SetRespHeaderUint64(w, "uint64", 64)

		assert.Equal(t, w.Header().Get("Float32"), "1.25")
		assert.Equal(t, w.Header().Get("Float64"), "2.5")
		assert.Equal(t, w.Header().Get("Uint"), "128")
		assert.Equal(t, w.Header().Get("Uint32"), "32")
		assert.Equal(t, w.Header().Get("Uint64"), "64")

		f32, err := GetRespHeaderFloat32(w, "float32")
		assert.NoError(t, err)
		assert.Equal(t, f32, float32(1.25))

		f64, err := GetRespHeaderFloat64(w, "float64")
		assert.NoError(t, err)
		assert.Equal(t, f64, 2.5)

		u, err := GetRespHeaderUint(w, "uint")
		assert.NoError(t, err)
		assert.Equal(t, u, uint(128))

		u32, err := GetRespHeaderUint32(w, "uint32")
		assert.NoError(t, err)
		assert.Equal(t, u32, uint32(32))

		u64, err := GetRespHeaderUint64(w, "uint64")
		assert.NoError(t, err)
		assert.Equal(t, u64, uint64(64))

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		SetReqHeaderFloat32(req, "float32", 1.25)
		SetReqHeaderFloat64(req, "float64", 2.5)
		SetReqHeaderUint(req, "uint", 128)
		SetReqHeaderUint32(req, "uint32", 32)
		SetReqHeaderUint64(req, "uint64", 64)

		f32, err = GetReqHeaderFloat32(req, "float32")
		assert.NoError(t, err)
		assert.Equal(t, f32, float32(1.25))

		f64, err = GetReqHeaderFloat64(req, "float64")
		assert.NoError(t, err)
		assert.Equal(t, f64, 2.5)

		u, err = GetReqHeaderUint(req, "uint")
		assert.NoError(t, err)
		assert.Equal(t, u, uint(128))

		u32, err = GetReqHeaderUint32(req, "uint32")
		assert.NoError(t, err)
		assert.Equal(t, u32, uint32(32))

		u64, err = GetReqHeaderUint64(req, "uint64")
		assert.NoError(t, err)
		assert.Equal(t, u64, uint64(64))
	})
}

func TestDecodeJSONInvalidTarget(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{}`))

	err := DecodeJSON(req, struct{}{})
	jsonErr := assert.ErrorAsType[*JSONTargetError](t, err)

	assert.NotNil(t, jsonErr.Err)
	assert.ErrorAsType[*json.SemanticError](t, err)
}

func TestTimeParams(t *testing.T) {
	layout := time.DateOnly
	want := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)

	t.Run("path", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.SetPathValue("at", "2024-01-02")

		got, err := PathValueTime(req, "at", layout)
		assert.NoError(t, err)
		assert.True(t, got.Equal(want))
	})

	t.Run("query", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/?at=2024-01-02", nil)

		got, err := QueryParamTime(req, "at", layout)
		assert.NoError(t, err)
		assert.True(t, got.Equal(want))
	})

	t.Run("form", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("at=2024-01-02"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		got, err := FormValueTime(req, "at", layout)
		assert.NoError(t, err)
		assert.True(t, got.Equal(want))
	})

	t.Run("empty", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)

		got, err := QueryParamTime(req, "at", layout)
		assert.NoError(t, err)
		assert.True(t, got.IsZero())
	})

	t.Run("invalid", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/?at=nope", nil)

		_, err := QueryParamTime(req, "at", layout)
		assert.NotNil(t, err)
	})
}
