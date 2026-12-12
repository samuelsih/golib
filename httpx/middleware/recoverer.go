package middleware

import (
	"log/slog"
	"net/http"
	"runtime"
	"unsafe"

	"github.com/samuelsih/golib/httpx"
	"github.com/samuelsih/golib/httpx/pbd"
)

// PanicValues holds the panic data that RecovererCfg.LogPanicFunc receives.
type PanicValues struct {
	Value any
	Stack []byte
}

// RecovererCfg configures the recoverer middleware.
type RecovererCfg struct {
	// StackSizeBytes is the maximum number of stack bytes to capture.
	// A value of zero or less uses 4096.
	StackSizeBytes int

	// LogPanicFunc receives each recovered panic. A nil value uses
	// RecovererWriteSlog.
	LogPanicFunc func(r *http.Request, v PanicValues)

	// PanicRespFunc writes the response after a panic. A nil value uses
	// RecovererWritePbd.
	PanicRespFunc func(w http.ResponseWriter, r *http.Request) error
}

// RecovererDefaultCfg returns a config that captures 4096 stack bytes, logs
// with RecovererWriteSlog, and writes an RFC 9457 500 response with
// RecovererWritePbd.
func RecovererDefaultCfg() RecovererCfg {
	return RecovererCfg{
		StackSizeBytes: 4 << 10,
		LogPanicFunc:   RecovererWriteSlog,
		PanicRespFunc:  RecovererWritePbd,
	}
}

// RecovererWritePbd writes an RFC 9457 500 response. It skips the response for
// a WebSocket upgrade request.
func RecovererWritePbd(w http.ResponseWriter, r *http.Request) error {
	if r.Header.Get("Connection") != "Upgrade" {
		return pbd.New(http.StatusInternalServerError).Write(w)
	}

	return nil
}

// RecovererWriteSlog writes panic data to the default slog logger at error
// level.
func RecovererWriteSlog(r *http.Request, v PanicValues) {
	slog.ErrorContext(r.Context(), "panic recovered",
		slog.String("method", r.Method),
		slog.String("path", r.URL.Path),
		slog.String("request_id", GetReqID(r.Context())),
		slog.Any("panic", v.Value),
		slog.String("stack", unsafe.String(unsafe.SliceData(v.Stack), len(v.Stack))),
	)
}

// Recoverer recovers a panic, logs it, and calls PanicRespFunc. It panics
// again on http.ErrAbortHandler so that net/http aborts the request.
func Recoverer(cfg RecovererCfg) httpx.Middleware {
	if cfg.StackSizeBytes <= 0 {
		cfg.StackSizeBytes = 4 << 10
	}

	if cfg.LogPanicFunc == nil {
		cfg.LogPanicFunc = RecovererWriteSlog
	}

	if cfg.PanicRespFunc == nil {
		cfg.PanicRespFunc = RecovererWritePbd
	}

	return func(next httpx.HandlerFunc) httpx.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) (err error) {
			defer func() {
				panicValue := recover()
				if panicValue == nil {
					return
				}

				if panicValue == http.ErrAbortHandler {
					panic(panicValue)
				}

				stack := make([]byte, cfg.StackSizeBytes)
				n := runtime.Stack(stack, false)

				cfg.LogPanicFunc(r, PanicValues{
					Value: panicValue,
					Stack: stack[:n],
				})

				err = cfg.PanicRespFunc(w, r)
			}()

			return next(w, r)
		}
	}
}
