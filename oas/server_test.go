package oas

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/guregu/null/v6"
)

type bindRequest struct {
	Target        string   `path:"target"`
	Authorization string   `header:"authorization"`
	Session       string   `cookie:"session"`
	UsePagination bool     `query:"usePagination"`
	Page          int      `query:"page"`
	Limit         null.Int `query:"limit"`
	Body          struct {
		Name string `json:"name"`
	} `parse:"json"`
}

type bindResponse struct {
	Name string `json:"name"`
}

func TestBind(t *testing.T) {
	r := New(Info{Title: "Test API"})

	var (
		got    bindRequest
		called bool
	)

	r.Post("/path/{target}", func(c Ctx[bindRequest]) (JSONResp[bindResponse], error) {
		got = c.Data()
		called = true
		c.W().Header().Set("x-request-id", "req-1")

		return JSONResp[bindResponse]{Body: bindResponse{Name: c.Data().Body.Name}}, nil
	})

	req := httptest.NewRequest(
		http.MethodPost,
		"/path/target?usePagination=true&page=2&limit=10",
		strings.NewReader(`{"name":"Ada"}`),
	)
	req.Header.Set("Authorization", "Bearer token")
	req.AddCookie(&http.Cookie{Name: "session", Value: "cookie-token"})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !called {
		t.Fatal("handler was not called")
	}

	want := bindRequest{
		Target:        "target",
		Authorization: "Bearer token",
		Session:       "cookie-token",
		UsePagination: true,
		Page:          2,
		Limit:         null.IntFrom(10),
	}
	want.Body.Name = "Ada"

	if got != want {
		t.Fatalf("data = %#v, want %#v", got, want)
	}

	if header := rec.Header().Get("x-request-id"); header != "req-1" {
		t.Fatalf("x-request-id = %q, want %q", header, "req-1")
	}
	if contentType := rec.Header().Get("Content-Type"); contentType != "application/json" {
		t.Fatalf("Content-Type = %q, want %q", contentType, "application/json")
	}
	if body := rec.Body.String(); body != `{"name":"Ada"}` {
		t.Fatalf("body = %q, want %q", body, `{"name":"Ada"}`)
	}
}

func TestBindForm(t *testing.T) {
	type formRequest struct {
		Name  string   `form:"name"`
		Age   int      `form:"age"`
		Limit null.Int `form:"limit"`
	}

	r := New(Info{Title: "Test API"})

	var got formRequest

	r.Post("/form", func(c Ctx[formRequest]) (EmptyResp, error) {
		got = c.Data()
		return EmptyResp{}, nil
	})

	req := httptest.NewRequest(
		http.MethodPost,
		"/form?name=query-should-be-ignored",
		strings.NewReader("name=Ada&age=36&limit=10"),
	)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	want := formRequest{Name: "Ada", Age: 36, Limit: null.IntFrom(10)}
	if got != want {
		t.Fatalf("data = %#v, want %#v", got, want)
	}
}

func TestResponses(t *testing.T) {
	t.Run("json", func(t *testing.T) {
		testResponse(t, JSONResp[struct{}]{Body: struct{}{}}, "{}", "application/json")
	})
	t.Run("bytes", func(t *testing.T) {
		testResponse(t, ByteResp([]byte("raw bytes")), "raw bytes", "text/plain; charset=utf-8")
	})
	t.Run("string", func(t *testing.T) {
		testResponse(t, StringResp("hello"), "hello", "text/plain; charset=utf-8")
	})
	t.Run("empty", func(t *testing.T) {
		testResponse(t, EmptyResp{}, "", "")
	})
}

func testResponse[T Responder](t *testing.T, response T, wantBody, wantType string) {
	t.Helper()

	r := New(Info{Title: "Test API"})
	r.Get("/", func(Ctx[struct{}]) (T, error) {
		return response, nil
	})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if body := rec.Body.String(); body != wantBody {
		t.Fatalf("body = %q, want %q", body, wantBody)
	}
	if got := rec.Header().Get("Content-Type"); got != wantType {
		t.Fatalf("Content-Type = %q, want %q", got, wantType)
	}
}
