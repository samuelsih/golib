package middleware

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samuelsih/golib/assert"
	"github.com/samuelsih/golib/httpx"
	"github.com/samuelsih/golib/httpx/pbd"
)

func TestRecovererWrites500(t *testing.T) {
	var (
		got    PanicValues
		gotReq *http.Request
		calls  int
	)

	router := httpx.NewRouter()
	router.Get("/panic", func(http.ResponseWriter, *http.Request) error {
		panic("boom")
	}, Recoverer(RecovererCfg{
		LogPanicFunc: func(r *http.Request, v PanicValues) {
			gotReq = r
			got = v
			calls++
		},
	}))

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/panic", nil))

	assert.Equal(t, rec.Code, http.StatusInternalServerError)
	assert.Equal(t, rec.Header().Get("Content-Type"), pbd.ContentType)
	assert.Equal(t, calls, 1)
	assert.NotNil(t, gotReq)
	assert.Equal(t, got.Value, "boom")
}

func TestRecovererCustomPanicResp(t *testing.T) {
	router := httpx.NewRouter()
	router.Get("/panic", func(http.ResponseWriter, *http.Request) error {
		panic("boom")
	}, Recoverer(RecovererCfg{
		LogPanicFunc: func(*http.Request, PanicValues) {},
		PanicRespFunc: func(w http.ResponseWriter, _ *http.Request) error {
			w.WriteHeader(http.StatusServiceUnavailable)
			return nil
		},
	}))

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/panic", nil))

	assert.Equal(t, rec.Code, http.StatusServiceUnavailable)
}

func TestRecovererSkipsWebsocketResponse(t *testing.T) {
	router := httpx.NewRouter()
	router.Get("/panic", func(http.ResponseWriter, *http.Request) error {
		panic("boom")
	}, Recoverer(RecovererCfg{
		LogPanicFunc: func(*http.Request, PanicValues) {},
	}))

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	req.Header.Set("Connection", "Upgrade")

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, rec.Code, http.StatusOK)
	assert.Equal(t, rec.Body.Len(), 0)
}

func TestRecovererDoesNotChangeError(t *testing.T) {
	wantErr := errors.New("handler error")

	handler := Recoverer(RecovererCfg{
		LogPanicFunc: func(*http.Request, PanicValues) {
			t.Error("LogPanicFunc must not run without a panic")
		},
	})(
		func(http.ResponseWriter, *http.Request) error {
			return wantErr
		},
	)

	err := handler(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

	assert.ErrorIs(t, err, wantErr)
}

func TestRecovererRepanicsAbortHandler(t *testing.T) {
	handler := Recoverer(RecovererCfg{
		LogPanicFunc: func(*http.Request, PanicValues) {
			t.Error("LogPanicFunc must not run for http.ErrAbortHandler")
		},
	})(
		func(http.ResponseWriter, *http.Request) error {
			panic(http.ErrAbortHandler)
		},
	)

	defer func() {
		assert.Equal(t, recover(), http.ErrAbortHandler)
	}()

	_ = handler(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
}

func TestRecovererDefaultLogsSlog(t *testing.T) {
	previous := slog.Default()

	var buf bytes.Buffer
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))

	defer slog.SetDefault(previous)

	handler := Recoverer(RecovererCfg{})(
		func(http.ResponseWriter, *http.Request) error {
			panic("boom")
		},
	)

	_ = handler(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/panic", nil))

	out := buf.String()
	assert.True(t, strings.Contains(out, "panic recovered"))
	assert.True(t, strings.Contains(out, "boom"))
	assert.True(t, strings.Contains(out, "path=/panic"))
}
