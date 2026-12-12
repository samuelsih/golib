package middleware

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samuelsih/golib/assert"
	"github.com/samuelsih/golib/httpx/pbd"
)

func TestLoggerLogsRequest(t *testing.T) {
	var (
		got    LogValues
		gotReq *http.Request
		calls  int
	)

	handler := Logger(LoggerCfg{
		LogFunc: func(r *http.Request, v LogValues) {
			gotReq = r
			got = v
			calls++
		},
	})(
		func(w http.ResponseWriter, _ *http.Request) error {
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, "hello")
			return nil
		},
	)

	req := httptest.NewRequest(http.MethodPost, "/users?active=1", nil)
	req.Host = "api.example.com"
	req.Header.Set("User-Agent", "test-agent")
	req.RemoteAddr = "203.0.113.5:4321"
	req = req.WithContext(context.WithValue(req.Context(), RequestIDKey, "req-1"))

	writer := newLoggerTestWriter()
	err := handler(writer, req)

	assert.NoError(t, err)
	assert.True(t, gotReq == req)
	assert.Equal(t, calls, 1)
	assert.Equal(t, writer.status, http.StatusCreated)
	assert.Equal(t, writer.body.String(), "hello")
	assert.Equal(t, got.ReqID, "req-1")
	assert.Equal(t, got.Method, http.MethodPost)
	assert.Equal(t, got.Path, "/users")
	assert.Equal(t, got.Host, "api.example.com")
	assert.Equal(t, got.StatusCode, http.StatusCreated)
	assert.Equal(t, got.UserAgent, "test-agent")
	assert.Equal(t, got.ClientIP, "203.0.113.5")
	assert.Equal(t, got.RespSizeBytes, uint64(5))
	assert.Nil(t, got.Err)
}

func TestLoggerDefaultStatus(t *testing.T) {
	var got LogValues
	called := false

	handler := Logger(LoggerCfg{
		LogFunc: func(_ *http.Request, v LogValues) { got = v },
	})(
		func(http.ResponseWriter, *http.Request) error {
			called = true
			return nil
		},
	)

	req := httptest.NewRequest(http.MethodGet, "/", nil)

	err := handler(newLoggerTestWriter(), req)

	assert.NoError(t, err)
	assert.True(t, called)
	assert.Equal(t, got.StatusCode, http.StatusOK)
	assert.Nil(t, got.Err)
}

func TestLoggerImplicitStatus(t *testing.T) {
	var got LogValues

	handler := Logger(LoggerCfg{
		LogFunc: func(_ *http.Request, v LogValues) { got = v },
	})(
		func(w http.ResponseWriter, _ *http.Request) error {
			_, err := io.WriteString(w, "hello")
			return err
		},
	)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	writer := newLoggerTestWriter()

	err := handler(writer, req)

	assert.NoError(t, err)
	assert.Equal(t, got.StatusCode, http.StatusOK)
	assert.Equal(t, got.RespSizeBytes, uint64(5))
	assert.Equal(t, writer.status, http.StatusOK)
	assert.Equal(t, writer.body.String(), "hello")
}

func TestLoggerClientIP(t *testing.T) {
	var got LogValues
	called := false

	logger := Logger(LoggerCfg{
		LogFunc: func(_ *http.Request, v LogValues) { got = v },
	})(
		func(http.ResponseWriter, *http.Request) error {
			called = true
			return nil
		},
	)

	handler := ClientIPFromHeader("X-Real-IP")(logger)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Real-IP", "203.0.113.10")

	err := handler(newLoggerTestWriter(), req)

	assert.NoError(t, err)
	assert.True(t, called)
	assert.Equal(t, got.ClientIP, "203.0.113.10")
}

func TestLoggerClientIPFunc(t *testing.T) {
	var got LogValues

	handler := Logger(LoggerCfg{
		ClientIPFunc: LoggerClientIPHeader("X-Real-IP"),
		LogFunc:      func(_ *http.Request, v LogValues) { got = v },
	})(
		func(http.ResponseWriter, *http.Request) error {
			return nil
		},
	)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Real-IP", "203.0.113.10")

	err := handler(newLoggerTestWriter(), req)

	assert.NoError(t, err)
	assert.Equal(t, got.ClientIP, "203.0.113.10")
}

func TestLoggerErrorStatus(t *testing.T) {
	t.Run("written status wins", func(t *testing.T) {
		var (
			got      LogValues
			sentinel = errors.New("boom")
		)

		handler := Logger(LoggerCfg{
			LogFunc: func(_ *http.Request, v LogValues) { got = v },
		})(
			func(w http.ResponseWriter, _ *http.Request) error {
				w.WriteHeader(http.StatusConflict)
				return sentinel
			},
		)

		err := handler(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

		assert.ErrorIs(t, err, sentinel)
		assert.Equal(t, got.StatusCode, http.StatusConflict)
		assert.ErrorIs(t, got.Err, sentinel)
	})

	t.Run("written body wins", func(t *testing.T) {
		var got LogValues

		sentinel := errors.New("boom")

		handler := Logger(LoggerCfg{
			LogFunc: func(_ *http.Request, v LogValues) { got = v },
		})(
			func(w http.ResponseWriter, _ *http.Request) error {
				_, _ = io.WriteString(w, "hello")
				return sentinel
			},
		)

		err := handler(newLoggerTestWriter(), httptest.NewRequest(http.MethodGet, "/", nil))

		assert.ErrorIs(t, err, sentinel)
		assert.Equal(t, got.StatusCode, http.StatusOK)
		assert.Equal(t, got.RespSizeBytes, uint64(5))
	})

	t.Run("problem status", func(t *testing.T) {
		var got LogValues

		handler := Logger(LoggerCfg{
			LogFunc: func(_ *http.Request, v LogValues) { got = v },
		})(
			func(http.ResponseWriter, *http.Request) error {
				return pbd.New(http.StatusNotFound)
			},
		)

		err := handler(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

		assert.NotNil(t, err)
		assert.Equal(t, got.StatusCode, http.StatusNotFound)
		assert.NotNil(t, got.Err)
	})

	t.Run("internal server error", func(t *testing.T) {
		var got LogValues

		handler := Logger(LoggerCfg{
			LogFunc: func(_ *http.Request, v LogValues) { got = v },
		})(
			func(http.ResponseWriter, *http.Request) error {
				return errors.New("boom")
			},
		)

		err := handler(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

		assert.NotNil(t, err)
		assert.Equal(t, got.StatusCode, http.StatusInternalServerError)
		assert.NotNil(t, got.Err)
	})
}

func TestLoggerNilLogFunc(t *testing.T) {
	called := false

	handler := Logger(LoggerCfg{})(
		func(w http.ResponseWriter, _ *http.Request) error {
			called = true
			_, err := io.WriteString(w, "hello")
			return err
		},
	)

	writer := newLoggerTestWriter()
	err := handler(writer, httptest.NewRequest(http.MethodGet, "/", nil))

	assert.NoError(t, err)
	assert.True(t, called)
	assert.Equal(t, writer.body.String(), "hello")
}

type loggerTestWriter struct {
	header http.Header
	status int
	body   strings.Builder
}

func newLoggerTestWriter() *loggerTestWriter {
	return &loggerTestWriter{header: make(http.Header)}
}

func (w *loggerTestWriter) Header() http.Header {
	return w.header
}

func (w *loggerTestWriter) WriteHeader(status int) {
	w.status = status
}

func (w *loggerTestWriter) Write(p []byte) (int, error) {
	return w.body.Write(p)
}
