package middleware

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samuelsih/golib/assert"
	"github.com/samuelsih/golib/httpx"
)

func TestLimitReadRoute(t *testing.T) {
	router := httpx.NewRouter()
	router.Post("/", limitTestHandler, LimitRead(10, limitTestCfg()))

	t.Run("within limit", func(t *testing.T) {
		rec := serveLimit(t, router, "/", "hello")

		assert.Equal(t, rec.Code, http.StatusOK)
		assert.Equal(t, rec.Body.String(), "hello")
	})

	t.Run("over limit", func(t *testing.T) {
		rec := serveLimit(t, router, "/", "hello world")

		assert.Equal(t, rec.Code, http.StatusRequestEntityTooLarge)
		assert.Equal(t, rec.Body.String(), limitErrorMessage)
	})
}

func TestLimitReadRouteGroup(t *testing.T) {
	router := httpx.NewRouter()
	router.Group(func(r *httpx.Router) {
		r.Use(LimitRead(10, limitTestCfg()))
		r.Post("/group", limitTestHandler)
	})

	t.Run("within limit", func(t *testing.T) {
		rec := serveLimit(t, router, "/group", "hello")

		assert.Equal(t, rec.Code, http.StatusOK)
		assert.Equal(t, rec.Body.String(), "hello")
	})

	t.Run("over limit", func(t *testing.T) {
		rec := serveLimit(t, router, "/group", "hello world")

		assert.Equal(t, rec.Code, http.StatusRequestEntityTooLarge)
		assert.Equal(t, rec.Body.String(), limitErrorMessage)
	})
}

func TestLimitReadNestedGroups(t *testing.T) {
	t.Run("subgroup extends limit", func(t *testing.T) {
		router := httpx.NewRouter()
		router.Group(func(r *httpx.Router) {
			r.Use(LimitRead(5, limitTestCfg()))

			r.Group(func(r *httpx.Router) {
				r.Use(LimitRead(10, limitTestCfg()))
				r.Post("/inner", limitTestHandler)
			})
		})

		rec := serveLimit(t, router, "/inner", "hello!")

		assert.Equal(t, rec.Code, http.StatusOK)
		assert.Equal(t, rec.Body.String(), "hello!")
	})

	t.Run("subgroup shortens limit", func(t *testing.T) {
		router := httpx.NewRouter()
		router.Group(func(r *httpx.Router) {
			r.Use(LimitRead(10, limitTestCfg()))

			r.Group(func(r *httpx.Router) {
				r.Use(LimitRead(5, limitTestCfg()))
				r.Post("/inner", limitTestHandler)
			})
		})

		rec := serveLimit(t, router, "/inner", "hello!")

		assert.Equal(t, rec.Code, http.StatusRequestEntityTooLarge)
		assert.Equal(t, rec.Body.String(), limitErrorMessage)
	})
}

const limitErrorMessage = "body too large"

func limitTestCfg() ReadLimitCfg {
	return ReadLimitCfg{
		OnError: func(w http.ResponseWriter, _ *http.Request) error {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			_, _ = io.WriteString(w, limitErrorMessage)
			return nil
		},
	}
}

func limitTestHandler(w http.ResponseWriter, r *http.Request) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}

	_, err = w.Write(body)

	return err
}

func serveLimit(t *testing.T, handler http.Handler, path, body string) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(body))
	handler.ServeHTTP(rec, req)

	return rec
}
