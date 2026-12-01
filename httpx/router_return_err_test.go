package httpx

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/samuelsih/golib/assert"
	"github.com/samuelsih/golib/httpx/pbd"
)

func testReterRequest(t *testing.T, r *ReterRouter, method, target string) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), method, target, nil))

	return rec
}

func TestRouterReterCustomErrorHandler(t *testing.T) {
	wantErr := errors.New("boom")

	var gotErr error

	r := NewReterRouter()
	r.Get("/route", func(http.ResponseWriter, *http.Request) error {
		return wantErr
	})
	r.errorHandler = func(w http.ResponseWriter, _ *http.Request, err error) {
		gotErr = err

		w.WriteHeader(http.StatusBadGateway)
		_, _ = io.WriteString(w, "handled")
	}

	rec := testReterRequest(t, r, http.MethodGet, "/route")
	assert.Equal(t, rec.Code, http.StatusBadGateway)
	assert.Equal(t, rec.Body.String(), "handled")
	assert.Equal(t, gotErr, wantErr)
}

func TestRouterReterDefaultErrorHandler(t *testing.T) {
	r := NewReterRouter()
	r.Get("/generic", func(http.ResponseWriter, *http.Request) error {
		return errors.New("sensitive detail")
	})
	r.Get("/problem", func(http.ResponseWriter, *http.Request) error {
		return pbd.New(http.StatusUnprocessableEntity, pbd.WithDetail("invalid email"))
	})

	rec := testReterRequest(t, r, http.MethodGet, "/generic")
	assert.Equal(t, rec.Code, http.StatusInternalServerError)
	assert.Equal(t, rec.Body.String(), "Internal Server Error\n")

	rec = testReterRequest(t, r, http.MethodGet, "/problem")
	assert.Equal(t, rec.Code, http.StatusUnprocessableEntity)
	assert.Equal(t, rec.Header().Get("Content-Type"), pbd.ContentType)
}

func TestRouterReterMiddlewareOrder(t *testing.T) {
	var calls []string

	trace := func(name string) ReterMiddleware {
		return func(next ReterHandlerFunc) ReterHandlerFunc {
			return func(w http.ResponseWriter, req *http.Request) error {
				calls = append(calls, name)
				return next(w, req)
			}
		}
	}

	r := NewReterRouter()
	r.Use(trace("global-1"), trace("global-2"))
	r.errorHandler = func(w http.ResponseWriter, _ *http.Request, _ error) {
		calls = append(calls, "error")
		_, _ = io.WriteString(w, "error")
	}
	r.Get("/route", func(http.ResponseWriter, *http.Request) error {
		calls = append(calls, "handler")
		return errors.New("boom")
	}, trace("route-1"), trace("route-2"))

	rec := testReterRequest(t, r, http.MethodGet, "/route")
	assert.Equal(t, rec.Code, http.StatusOK)
	assert.Equal(t, rec.Body.String(), "error")
	assert.Equal(t, calls, []string{"global-1", "global-2", "route-1", "route-2", "handler", "error"})
}

func TestRouterReterNotFound(t *testing.T) {
	var calls []string

	r := NewReterRouter()
	r.Use(func(next ReterHandlerFunc) ReterHandlerFunc {
		return func(w http.ResponseWriter, req *http.Request) error {
			calls = append(calls, "middleware")
			return next(w, req)
		}
	})
	r.errorHandler = func(w http.ResponseWriter, _ *http.Request, _ error) {
		calls = append(calls, "error")
		w.WriteHeader(http.StatusTeapot)
	}
	r.NotFound(func(http.ResponseWriter, *http.Request) error {
		return errors.New("missing")
	})

	rec := testReterRequest(t, r, http.MethodGet, "/missing")
	assert.Equal(t, rec.Code, http.StatusTeapot)
	assert.Equal(t, calls, []string{"middleware", "error"})
}
