package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/samuelsih/golib/assert"
	"github.com/samuelsih/golib/httpx"
)

func TestClientIPFromRemoteAddr(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "203.0.113.5:4321"

		assert.Equal(t, serveClientIP(t, ClientIPFromRemoteAddr(), req), "203.0.113.5")
	})

	t.Run("invalid", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "invalid"

		assert.Equal(t, serveClientIP(t, ClientIPFromRemoteAddr(), req), "")
	})
}

func TestClientIPFromHeader(t *testing.T) {
	newRequest := func(remoteAddr string) *http.Request {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = remoteAddr

		return req
	}

	t.Run("header value", func(t *testing.T) {
		req := newRequest("198.51.100.7:1234")
		req.Header.Set("X-Real-IP", "203.0.113.10")

		assert.Equal(t, serveClientIP(t, ClientIPFromHeader("X-Real-IP"), req), "203.0.113.10")
	})

	t.Run("last value wins", func(t *testing.T) {
		req := newRequest("198.51.100.7:1234")
		req.Header.Set("X-Real-IP", "203.0.113.10")
		req.Header.Add("X-Real-IP", "203.0.113.11")

		assert.Equal(t, serveClientIP(t, ClientIPFromHeader("X-Real-IP"), req), "203.0.113.11")
	})

	t.Run("missing header", func(t *testing.T) {
		req := newRequest("198.51.100.7:1234")

		assert.Equal(t, serveClientIP(t, ClientIPFromHeader("X-Real-IP"), req), "")
	})

	t.Run("empty header name", func(t *testing.T) {
		req := newRequest("198.51.100.7:1234")

		assert.Equal(t, serveClientIP(t, ClientIPFromHeader(""), req), "")
	})

	t.Run("untrusted peer", func(t *testing.T) {
		req := newRequest("198.51.100.7:1234")
		req.Header.Set("X-Real-IP", "203.0.113.10")

		assert.Equal(t, serveClientIP(t, ClientIPFromHeader("X-Real-IP", "10.0.0.0/8"), req), "198.51.100.7")
	})

	t.Run("trusted peer", func(t *testing.T) {
		req := newRequest("10.1.2.3:1234")
		req.Header.Set("X-Real-IP", "203.0.113.10")

		assert.Equal(t, serveClientIP(t, ClientIPFromHeader("X-Real-IP", "10.0.0.0/8"), req), "203.0.113.10")
	})

	t.Run("invalid prefix", func(t *testing.T) {
		req := newRequest("198.51.100.7:1234")
		req.Header.Set("X-Real-IP", "203.0.113.10")

		assert.Equal(t, serveClientIP(t, ClientIPFromHeader("X-Real-IP", "bad"), req), "")
	})
}

func serveClientIP(t *testing.T, mw httpx.Middleware, req *http.Request) string {
	t.Helper()

	var got string

	handler := mw(func(_ http.ResponseWriter, r *http.Request) error {
		got = GetClientIP(r.Context())
		return nil
	})

	err := handler(httptest.NewRecorder(), req)

	assert.NoError(t, err)

	return got
}
