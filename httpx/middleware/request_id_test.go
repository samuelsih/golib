package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/samuelsih/golib/assert"
	"github.com/samuelsih/golib/httpx"
)

func TestReqID(t *testing.T) {
	t.Run("reuses incoming header", func(t *testing.T) {
		const want = "incoming-request-id"

		var got string

		handler := ReqID()(func(_ http.ResponseWriter, r *http.Request) error {
			got = GetReqID(r.Context())
			return nil
		})

		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
		req.Header.Set(ReqIDHeader, want)

		err := handler(httptest.NewRecorder(), req)

		assert.NoError(t, err)
		assert.Equal(t, got, want)
	})

	t.Run("generates when header is empty", func(t *testing.T) {
		var got string

		handler := ReqID()(func(_ http.ResponseWriter, r *http.Request) error {
			got = GetReqID(r.Context())
			return nil
		})

		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
		req.Header.Set(ReqIDHeader, "")

		err := handler(httptest.NewRecorder(), req)

		assert.NoError(t, err)
		assert.NotEqual(t, got, "")
	})

	t.Run("generates a different ID per request", func(t *testing.T) {
		var got []string

		handler := ReqID()(func(_ http.ResponseWriter, r *http.Request) error {
			got = append(got, GetReqID(r.Context()))
			return nil
		})

		for range 2 {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			assert.NoError(t, handler(httptest.NewRecorder(), req))
		}

		assert.Equal(t, len(got), 2)
		assert.NotEqual(t, got[0], got[1])
	})

	t.Run("does not mutate the original request context", func(t *testing.T) {
		var got string

		handler := ReqID()(func(_ http.ResponseWriter, r *http.Request) error {
			got = GetReqID(r.Context())
			return nil
		})

		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)

		err := handler(httptest.NewRecorder(), req)

		assert.NoError(t, err)
		assert.NotEqual(t, got, "")
		assert.Equal(t, GetReqID(req.Context()), "")
	})

	t.Run("uses a custom header", func(t *testing.T) {
		const (
			header = "X-Correlation-Id"
			want   = "correlation-id"
		)

		oldHeader := ReqIDHeader
		ReqIDHeader = header
		t.Cleanup(func() { ReqIDHeader = oldHeader })

		var got string

		handler := ReqID()(func(_ http.ResponseWriter, r *http.Request) error {
			got = GetReqID(r.Context())
			return nil
		})

		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
		req.Header.Set(header, want)

		err := handler(httptest.NewRecorder(), req)

		assert.NoError(t, err)
		assert.Equal(t, got, want)
	})

	t.Run("returns the next handler error", func(t *testing.T) {
		wantErr := errors.New("boom")

		var got string

		handler := ReqID()(func(_ http.ResponseWriter, r *http.Request) error {
			got = GetReqID(r.Context())
			return wantErr
		})

		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)

		err := handler(httptest.NewRecorder(), req)

		assert.ErrorIs(t, err, wantErr)
		assert.NotEqual(t, got, "")
	})
}

func TestReqIDWithRouter(t *testing.T) {
	var got string

	router := httpx.NewRouter()
	router.Use(ReqID())
	router.Get("/", func(_ http.ResponseWriter, r *http.Request) error {
		got = GetReqID(r.Context())
		return nil
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	router.ServeHTTP(rec, req)

	assert.Equal(t, rec.Code, http.StatusOK)
	assert.NotEqual(t, got, "")
}

func TestGetReqID(t *testing.T) {
	t.Run("missing value", func(t *testing.T) {
		assert.Equal(t, GetReqID(t.Context()), "")
	})

	t.Run("wrong value type", func(t *testing.T) {
		ctx := context.WithValue(t.Context(), RequestIDKey, 123)
		assert.Equal(t, GetReqID(ctx), "")
	})

	t.Run("stored value", func(t *testing.T) {
		ctx := context.WithValue(t.Context(), RequestIDKey, "request-id")
		assert.Equal(t, GetReqID(ctx), "request-id")
	})
}
