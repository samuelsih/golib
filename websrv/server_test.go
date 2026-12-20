package websrv

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samuelsih/golib/assert"
	"github.com/samuelsih/golib/oaspec"
)

func testInfo(title, version string) oaspec.Info {
	return oaspec.Info{Title: title, Version: version}
}

type transformRequest struct {
	Value string
}

func (r *transformRequest) Transform(req *http.Request) error {
	r.Value = req.URL.Query().Get("value")
	if r.Value == "fail" {
		return errors.New("transform failed")
	}

	return nil
}

type plainRequest struct {
	Value string
}

func TestRouterTransformsRequest(t *testing.T) {
	router := New(testInfo("test", "1"))

	called := false
	router.Get("/", func(ctx Ctx[transformRequest]) (StringResp, error) {
		called = true
		return StringResp(ctx.Data().Value), nil
	}, Operation{Summary: "get request"})

	req := httptest.NewRequest(http.MethodGet, "/?value=ok", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.True(t, called)
	assert.Equal(t, rec.Code, http.StatusOK)
	assert.Equal(t, rec.Body.String(), "ok")

	doc, err := router.OpenAPIDoc()
	assert.NoError(t, err)
	assert.NotNil(t, doc.Paths.Paths["/"])
}

func TestRouterTransformError(t *testing.T) {
	router := New(oaspec.Info{})

	called := false
	router.Get("/", func(Ctx[transformRequest]) (StringResp, error) {
		called = true
		return "", nil
	}, Operation{})

	req := httptest.NewRequest(http.MethodGet, "/?value=fail", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.False(t, called)
	assert.Equal(t, rec.Code, http.StatusInternalServerError)
}

func TestRouterWithoutTransformer(t *testing.T) {
	router := New(oaspec.Info{})

	router.Get("/", func(ctx Ctx[plainRequest]) (StringResp, error) {
		return StringResp(ctx.Data().Value), nil
	}, Operation{})

	req := httptest.NewRequest(http.MethodGet, "/?value=ignored", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, rec.Code, http.StatusOK)
	assert.Equal(t, rec.Body.String(), "")
}

func TestRouterServesOpenAPIDoc(t *testing.T) {
	router := New(testInfo("test", "1"))
	router.Get("/ping", func(Ctx[plainRequest]) (StringResp, error) {
		return "pong", nil
	}, Operation{Summary: "ping"})

	assert.NoError(t, router.ServeOpenAPIDoc("/docs"))

	t.Run("page", func(t *testing.T) {
		rec := serveRequest(router, http.MethodGet, "/docs")
		assert.Equal(t, rec.Code, http.StatusOK)
		assert.True(t, strings.Contains(rec.Body.String(), "/docs/spotlight/web-components.min.js"))
		assert.True(t, strings.Contains(rec.Body.String(), "/docs/spotlight/styles.min.css"))
		assert.True(t, strings.Contains(rec.Body.String(), `apiDescriptionUrl="/docs/openapi.json"`))
		assert.True(t, strings.Contains(rec.Body.String(), "/docs/openapi.json"))
	})

	t.Run("spec", func(t *testing.T) {
		rec := serveRequest(router, http.MethodGet, "/docs/openapi.json")
		assert.Equal(t, rec.Code, http.StatusOK)
		assert.True(t, strings.Contains(rec.Body.String(), `"title":"test"`))
		assert.True(t, strings.Contains(rec.Body.String(), "/ping"))
	})

	t.Run("script", func(t *testing.T) {
		rec := serveRequest(router, http.MethodGet, "/docs/spotlight/web-components.min.js")
		assert.Equal(t, rec.Code, http.StatusOK)
		assert.Equal(t, rec.Header().Get("Content-Type"), "text/javascript; charset=utf-8")
		assert.True(t, rec.Body.Len() > 0)
	})

	t.Run("styles", func(t *testing.T) {
		rec := serveRequest(router, http.MethodGet, "/docs/spotlight/styles.min.css")
		assert.Equal(t, rec.Code, http.StatusOK)
		assert.Equal(t, rec.Header().Get("Content-Type"), "text/css; charset=utf-8")
		assert.True(t, rec.Body.Len() > 0)
	})
}

func TestRouterServeOpenAPIDocRejectsRelativePath(t *testing.T) {
	router := New(oaspec.Info{})
	assert.NotNil(t, router.ServeOpenAPIDoc("docs"))
}

func serveRequest(router Router, method, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(method, target, nil))

	return rec
}

func TestRouterMethods(t *testing.T) {
	handler := func(ctx Ctx[transformRequest]) (StringResp, error) {
		return StringResp(ctx.Data().Value), nil
	}

	tests := []struct {
		name     string
		method   string
		register func(Router)
	}{
		{name: "get", method: http.MethodGet, register: func(r Router) { r.Get("/", handler, Operation{}) }},
		{name: "post", method: http.MethodPost, register: func(r Router) { r.Post("/", handler, Operation{}) }},
		{name: "put", method: http.MethodPut, register: func(r Router) { r.Put("/", handler, Operation{}) }},
		{name: "patch", method: http.MethodPatch, register: func(r Router) { r.Patch("/", handler, Operation{}) }},
		{name: "delete", method: http.MethodDelete, register: func(r Router) { r.Delete("/", handler, Operation{}) }},
		{name: "head", method: http.MethodHead, register: func(r Router) { r.Head("/", handler, Operation{}) }},
		{name: "options", method: http.MethodOptions, register: func(r Router) { r.Options("/", handler, Operation{}) }},
		{name: "connect", method: http.MethodConnect, register: func(r Router) { r.Connect("/", handler) }},
		{name: "trace", method: http.MethodTrace, register: func(r Router) { r.Trace("/", handler, Operation{}) }},
		{name: "query", method: "QUERY", register: func(r Router) { r.Query("/", handler) }},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			router := New(oaspec.Info{})
			test.register(router)

			req := httptest.NewRequest(test.method, "/?value=ok", nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			assert.Equal(t, rec.Code, http.StatusOK)

			if test.method != http.MethodHead {
				assert.Equal(t, rec.Body.String(), "ok")
			}
		})
	}
}
