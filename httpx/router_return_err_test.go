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

func testErrorRequest(t *testing.T, r *Router, method, target string) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), method, target, nil))

	return rec
}

func TestRouterCustomErrorHandler(t *testing.T) {
	wantErr := errors.New("boom")

	var gotErr error

	r := NewRouter()
	r.Get("/route", func(http.ResponseWriter, *http.Request) error {
		return wantErr
	})
	r.errorHandler = func(w http.ResponseWriter, _ *http.Request, err error) {
		gotErr = err

		w.WriteHeader(http.StatusBadGateway)
		_, _ = io.WriteString(w, "handled")
	}

	rec := testErrorRequest(t, r, http.MethodGet, "/route")
	assert.Equal(t, rec.Code, http.StatusBadGateway)
	assert.Equal(t, rec.Body.String(), "handled")
	assert.Equal(t, gotErr, wantErr)
}

func TestRouterDefaultErrorHandler(t *testing.T) {
	r := NewRouter()
	r.Get("/generic", func(http.ResponseWriter, *http.Request) error {
		return errors.New("sensitive detail")
	})
	r.Get("/problem", func(http.ResponseWriter, *http.Request) error {
		return pbd.New(http.StatusUnprocessableEntity, pbd.WithDetail("invalid email"))
	})

	rec := testErrorRequest(t, r, http.MethodGet, "/generic")
	assert.Equal(t, rec.Code, http.StatusInternalServerError)
	assert.Equal(t, rec.Body.String(), "Internal Server Error\n")

	rec = testErrorRequest(t, r, http.MethodGet, "/problem")
	assert.Equal(t, rec.Code, http.StatusUnprocessableEntity)
	assert.Equal(t, rec.Header().Get("Content-Type"), pbd.ContentType)
}

func TestRouterErrorMiddlewareOrder(t *testing.T) {
	var calls []string

	trace := func(name string) Middleware {
		return func(next HandlerFunc) HandlerFunc {
			return func(w http.ResponseWriter, req *http.Request) error {
				calls = append(calls, name)
				return next(w, req)
			}
		}
	}

	r := NewRouter()
	r.Use(trace("global-1"), trace("global-2"))
	r.errorHandler = func(w http.ResponseWriter, _ *http.Request, _ error) {
		calls = append(calls, "error")
		_, _ = io.WriteString(w, "error")
	}
	r.Get("/route", func(http.ResponseWriter, *http.Request) error {
		calls = append(calls, "handler")
		return errors.New("boom")
	}, trace("route-1"), trace("route-2"))

	rec := testErrorRequest(t, r, http.MethodGet, "/route")
	assert.Equal(t, rec.Code, http.StatusOK)
	assert.Equal(t, rec.Body.String(), "error")
	assert.Equal(t, calls, []string{"global-1", "global-2", "route-1", "route-2", "handler", "error"})
}

func TestRouterNotFound(t *testing.T) {
	var calls []string

	r := NewRouter()
	r.Use(func(next HandlerFunc) HandlerFunc {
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

	rec := testErrorRequest(t, r, http.MethodGet, "/missing")
	assert.Equal(t, rec.Code, http.StatusTeapot)
	assert.Equal(t, calls, []string{"middleware", "error"})
}
