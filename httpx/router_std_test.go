package httpx

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/samuelsih/golib/assert"
)

func testRequest(t *testing.T, r *RouterStd, method, target string) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), method, target, nil))

	return rec
}

func testHandler(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, body)
	}
}

type traceRecorder struct {
	calls []string
}

func (tr *traceRecorder) middleware(name string) MiddlewareStd {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			tr.calls = append(tr.calls, name)
			next.ServeHTTP(w, req)
		})
	}
}

func TestRouterCustomNotFound(t *testing.T) {
	var gotMethod, gotPath string

	r := NewRouterStd()
	r.NotFound(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		gotMethod = req.Method
		gotPath = req.URL.Path

		w.WriteHeader(http.StatusTeapot)
		_, _ = io.WriteString(w, "custom not found")
	}))

	rec := testRequest(t, r, http.MethodGet, "/missing")
	assert.Equal(t, rec.Code, http.StatusTeapot)
	assert.Equal(t, rec.Body.String(), "custom not found")
	assert.Equal(t, gotMethod, http.MethodGet)
	assert.Equal(t, gotPath, "/missing")
}

func TestRouterGroupNotFoundIsImmutable(t *testing.T) {
	r := NewRouterStd()
	r.Group(func(g *RouterStd) {
		g.NotFound(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusTeapot)
			_, _ = io.WriteString(w, "group not found")
		}))
	})

	rec := testRequest(t, r, http.MethodGet, "/missing")
	assert.Equal(t, rec.Code, http.StatusNotFound)
	assert.Equal(t, rec.Body.String(), "404 page not found\n")
}

func TestRouterNotFoundRunsMiddleware(t *testing.T) {
	var trace traceRecorder

	r := NewRouterStd()
	r.Use(trace.middleware("global-1"), trace.middleware("global-2"))
	r.NotFound(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, "missing")
	}))

	rec := testRequest(t, r, http.MethodGet, "/missing")
	assert.Equal(t, rec.Code, http.StatusNotFound)
	assert.Equal(t, rec.Body.String(), "missing")
	assert.Equal(t, trace.calls, []string{"global-1", "global-2"})
}

func TestRouterMiddlewareOrder(t *testing.T) {
	var trace traceRecorder

	r := NewRouterStd()
	r.Use(trace.middleware("global-1"), trace.middleware("global-2"))
	r.Get("/route", func(w http.ResponseWriter, _ *http.Request) {
		trace.calls = append(trace.calls, "handler")
		_, _ = io.WriteString(w, "ok")
	}, trace.middleware("route-1"), trace.middleware("route-2"))

	rec := testRequest(t, r, http.MethodGet, "/route")
	assert.Equal(t, rec.Code, http.StatusOK)
	assert.Equal(t, rec.Body.String(), "ok")
	assert.Equal(t, trace.calls, []string{"global-1", "global-2", "route-1", "route-2", "handler"})
}

func TestRouterRouteMiddleware(t *testing.T) {
	var trace traceRecorder

	r := NewRouterStd()
	r.Get("/with", testHandler("with"), trace.middleware("route"))
	r.Get("/without", testHandler("without"))

	rec := testRequest(t, r, http.MethodGet, "/with")
	assert.Equal(t, rec.Code, http.StatusOK)
	assert.Equal(t, trace.calls, []string{"route"})

	trace.calls = nil

	rec = testRequest(t, r, http.MethodGet, "/without")
	assert.Equal(t, rec.Code, http.StatusOK)
	assert.Nil(t, trace.calls)
}

func TestRouterUseAfterRouteRegistration(t *testing.T) {
	var trace traceRecorder

	r := NewRouterStd()
	r.Get("/early", testHandler("early"))
	r.Use(trace.middleware("late"))
	r.Get("/late", testHandler("late"))

	rec := testRequest(t, r, http.MethodGet, "/early")
	assert.Equal(t, rec.Code, http.StatusOK)
	assert.Nil(t, trace.calls)

	rec = testRequest(t, r, http.MethodGet, "/late")
	assert.Equal(t, rec.Code, http.StatusOK)
	assert.Equal(t, trace.calls, []string{"late"})
}

func TestRouterGroup(t *testing.T) {
	tests := []struct {
		name      string
		target    string
		wantBody  string
		wantCalls []string
	}{
		{name: "root route", target: "/root", wantBody: "root", wantCalls: []string{"root"}},
		{name: "group route", target: "/group", wantBody: "group", wantCalls: []string{"root", "group"}},
		{name: "nested group route", target: "/nested", wantBody: "nested", wantCalls: []string{"root", "group", "nested"}},
		{name: "sibling group route", target: "/sibling", wantBody: "sibling", wantCalls: []string{"root"}},
		{name: "late parent route", target: "/late", wantBody: "late", wantCalls: []string{"root", "late"}},
	}

	var trace traceRecorder

	r := NewRouterStd()
	r.Use(trace.middleware("root"))
	r.Get("/root", testHandler("root"))

	r.Group(func(g *RouterStd) {
		g.Use(trace.middleware("group"))
		g.Get("/group", testHandler("group"))
		g.Group(func(g *RouterStd) {
			g.Use(trace.middleware("nested"))
			g.Get("/nested", testHandler("nested"))
		})
	})

	r.Group(func(g *RouterStd) {
		g.Get("/sibling", testHandler("sibling"))
	})

	r.Use(trace.middleware("late"))
	r.Get("/late", testHandler("late"))

	for tt := range slices.Values(tests) {
		t.Run(tt.name, func(t *testing.T) {
			trace.calls = nil

			rec := testRequest(t, r, http.MethodGet, tt.target)
			assert.Equal(t, rec.Code, http.StatusOK)
			assert.Equal(t, rec.Body.String(), tt.wantBody)
			assert.Equal(t, trace.calls, tt.wantCalls)
		})
	}
}
