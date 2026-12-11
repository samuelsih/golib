package middleware

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/samuelsih/golib/assert"
)

func TestCORSWithoutOrigin(t *testing.T) {
	called := false

	handler := CORS(CORSCfg{AllowOrigins: []string{"https://example.com"}})(
		func(http.ResponseWriter, *http.Request) error {
			called = true
			return nil
		},
	)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	err := handler(rec, req)

	assert.NoError(t, err)
	assert.True(t, called)
	assert.Equal(t, rec.Header().Get("Access-Control-Allow-Origin"), "")
	assert.Equal(t, len(rec.Header().Values("Vary")), 0)
}

func TestCORSAllowedOrigin(t *testing.T) {
	called := false

	handler := CORS(CORSCfg{AllowOrigins: []string{"https://example.com"}})(
		func(http.ResponseWriter, *http.Request) error {
			called = true
			return nil
		},
	)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Origin", "https://example.com")

	err := handler(rec, req)

	assert.NoError(t, err)
	assert.True(t, called)
	assert.Equal(t, rec.Header().Get("Access-Control-Allow-Origin"), "https://example.com")
	assert.Equal(t, rec.Header().Get("Access-Control-Allow-Credentials"), "")
	assert.Equal(t, rec.Header().Get("Access-Control-Allow-Methods"), "")
	assert.Equal(t, rec.Header().Values("Vary"), []string{"Origin"})
}

func TestCORSExposedHeaders(t *testing.T) {
	handler := CORS(CORSCfg{
		AllowOrigins:   []string{"https://example.com"},
		ExposedHeaders: []string{"X-Request-Id", "Content-Length"},
	})(
		func(http.ResponseWriter, *http.Request) error {
			return nil
		},
	)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Origin", "https://example.com")

	err := handler(rec, req)

	assert.NoError(t, err)
	assert.Equal(t, rec.Header().Get("Access-Control-Expose-Headers"), "X-Request-Id, Content-Length")
}

func TestCORSDisallowedOrigin(t *testing.T) {
	called := false

	handler := CORS(CORSCfg{AllowOrigins: []string{"https://example.com"}})(
		func(http.ResponseWriter, *http.Request) error {
			called = true
			return nil
		},
	)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Origin", "https://evil.example")

	err := handler(rec, req)

	assert.NoError(t, err)
	assert.True(t, called)
	assert.Equal(t, rec.Header().Get("Access-Control-Allow-Origin"), "")
	assert.Equal(t, len(rec.Header().Values("Vary")), 0)
}

func TestCORSEmptyOriginsAllowsNone(t *testing.T) {
	handler := CORS(CORSCfg{})(
		func(http.ResponseWriter, *http.Request) error {
			return nil
		},
	)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Origin", "https://example.com")

	err := handler(rec, req)

	assert.NoError(t, err)
	assert.Equal(t, rec.Header().Get("Access-Control-Allow-Origin"), "")
}

func TestCORSWildcardOrigin(t *testing.T) {
	handler := CORS(CORSCfg{AllowOrigins: []string{"*"}})(
		func(http.ResponseWriter, *http.Request) error {
			return nil
		},
	)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Origin", "https://example.com")

	err := handler(rec, req)

	assert.NoError(t, err)
	assert.Equal(t, rec.Header().Get("Access-Control-Allow-Origin"), "*")
	assert.Equal(t, rec.Header().Get("Access-Control-Allow-Credentials"), "")
}

func TestCORSPreflight(t *testing.T) {
	called := false

	handler := CORS(CORSCfg{
		AllowOrigins: []string{"https://example.com"},
		AllowMethods: []string{http.MethodGet, http.MethodPost},
		AllowHeaders: []string{"Content-Type", "Authorization"},
		MaxAge:       MaxAgeSeconds(600),
	})(
		func(http.ResponseWriter, *http.Request) error {
			called = true
			return nil
		},
	)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/", nil)
	req.Header.Set("Origin", "https://example.com")
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	req.Header.Set("Access-Control-Request-Headers", "Content-Type")

	err := handler(rec, req)

	assert.NoError(t, err)
	assert.False(t, called)
	assert.Equal(t, rec.Code, http.StatusNoContent)
	assert.Equal(t, rec.Header().Get("Access-Control-Allow-Origin"), "https://example.com")
	assert.Equal(t, rec.Header().Get("Access-Control-Allow-Methods"), "GET, POST")
	assert.Equal(t, rec.Header().Get("Access-Control-Allow-Headers"), "Content-Type, Authorization")
	assert.Equal(t, rec.Header().Get("Access-Control-Max-Age"), "600")
	assert.Equal(t, rec.Header().Values("Vary"), []string{
		"Origin",
		"Access-Control-Request-Method",
		"Access-Control-Request-Headers",
	})
}

func TestCORSAllowedOriginWithCredentials(t *testing.T) {
	handler := CORS(CORSCfg{
		AllowOrigins:     []string{"https://example.com"},
		AllowCredentials: true,
	})(
		func(http.ResponseWriter, *http.Request) error {
			return nil
		},
	)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Origin", "https://example.com")

	err := handler(rec, req)

	assert.NoError(t, err)
	assert.Equal(t, rec.Header().Get("Access-Control-Allow-Origin"), "https://example.com")
	assert.Equal(t, rec.Header().Get("Access-Control-Allow-Credentials"), "true")
}

func TestCORSMaxAgeZero(t *testing.T) {
	handler := CORS(CORSCfg{
		AllowOrigins: []string{"https://example.com"},
		MaxAge:       MaxAgeZero(),
	})(
		func(http.ResponseWriter, *http.Request) error {
			return nil
		},
	)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/", nil)
	req.Header.Set("Origin", "https://example.com")
	req.Header.Set("Access-Control-Request-Method", http.MethodGet)

	err := handler(rec, req)

	assert.NoError(t, err)
	assert.Equal(t, rec.Code, http.StatusNoContent)
	assert.Equal(t, rec.Header().Get("Access-Control-Max-Age"), "0")
}

func TestMaxAgeSecondsPanicsOnNonPositive(t *testing.T) {
	for _, seconds := range []int{0, -1} {
		t.Run(strconv.Itoa(seconds), func(t *testing.T) {
			defer func() {
				assert.NotNil(t, recover())
			}()

			MaxAgeSeconds(seconds)
		})
	}
}

func TestCORSPreflightDefaults(t *testing.T) {
	handler := CORS(CORSCfg{AllowOrigins: []string{"*"}})(
		func(http.ResponseWriter, *http.Request) error {
			return nil
		},
	)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/", nil)
	req.Header.Set("Origin", "https://example.com")
	req.Header.Set("Access-Control-Request-Method", http.MethodPut)
	req.Header.Set("Access-Control-Request-Headers", "X-Custom, Content-Type")

	err := handler(rec, req)

	assert.NoError(t, err)
	assert.Equal(t, rec.Code, http.StatusNoContent)
	assert.Equal(t, rec.Header().Get("Access-Control-Allow-Methods"), "GET, HEAD, POST")
	assert.Equal(t, rec.Header().Get("Access-Control-Allow-Headers"), "X-Custom, Content-Type")
	assert.Equal(t, rec.Header().Get("Access-Control-Max-Age"), "")
}

func TestCORSOptionsWithoutPreflight(t *testing.T) {
	called := false

	handler := CORS(CORSCfg{
		AllowOrigins: []string{"https://example.com"},
	})(
		func(http.ResponseWriter, *http.Request) error {
			called = true
			return nil
		},
	)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/", nil)
	req.Header.Set("Origin", "https://example.com")

	err := handler(rec, req)

	assert.NoError(t, err)
	assert.True(t, called)
	assert.Equal(t, rec.Header().Get("Access-Control-Allow-Origin"), "https://example.com")
	assert.Equal(t, rec.Header().Get("Access-Control-Allow-Methods"), "")
	assert.Equal(t, rec.Header().Get("Access-Control-Max-Age"), "")
}
