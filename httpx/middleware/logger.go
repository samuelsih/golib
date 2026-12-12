package middleware

import (
	"cmp"
	"errors"
	"log/slog"
	"net/http"
	"net/netip"
	"time"

	"github.com/samuelsih/golib/httpx"
	"github.com/samuelsih/golib/httpx/pbd"
)

// LogValues holds the request data that LoggerCfg.LogFunc receives.
type LogValues struct {
	ReqID         string
	Method        string
	Proto         string
	Path          string
	Host          string
	StatusCode    int
	DurationMs    int64
	UserAgent     string
	Referer       string
	ClientIP      string
	RespSizeBytes uint64
	Err           error
}

// LoggerCfg configures the logger middleware.
type LoggerCfg struct {
	ClientIPFunc func(r *http.Request) string
	LogFunc      func(r *http.Request, v LogValues)
}

// LoggerDefaultCfg returns a config that logs with LoggerWriteSlog.
func LoggerDefaultCfg() LoggerCfg {
	return LoggerCfg{
		ClientIPFunc: LoggerClientIPRemoteAddr(),
		LogFunc:      LoggerWriteSlog,
	}
}

// LoggerClientIPRemoteAddr returns a ClientIPFunc that reads the IP from
// http.Request.RemoteAddr. It returns "" for invalid input. Adapted from
// https://go-chi.io/#/pages/client_ip.
func LoggerClientIPRemoteAddr() func(r *http.Request) string {
	return func(r *http.Request) string {
		return extractClientIPFromRemoteAddr(r)
	}
}

// LoggerClientIPHeader returns a ClientIPFunc that reads the last header value,
// which must be one IP. Empty trustedIPPrefixes trusts every peer; peers outside
// the list use RemoteAddr. Invalid input returns "". Adapted from https://go-chi.io/#/pages/client_ip.
func LoggerClientIPHeader(header string, trustedIPPrefixes ...string) func(r *http.Request) string {
	prefixes := make([]netip.Prefix, 0, len(trustedIPPrefixes))
	for _, cidr := range trustedIPPrefixes {
		prefix, err := netip.ParsePrefix(cidr)
		if err != nil {
			return func(*http.Request) string { return "" }
		}

		prefixes = append(prefixes, prefix)
	}

	return func(r *http.Request) string {
		return extractClientIPFromHeader(r, header, prefixes)
	}
}

// LoggerWriteSlog writes LogValues to the default slog logger. It logs errors
// at error level and other requests at info level.
func LoggerWriteSlog(r *http.Request, v LogValues) {
	attrs := make([]slog.Attr, 0, 12)
	attrs = append(attrs,
		slog.String("method", v.Method),
		slog.String("proto", v.Proto),
		slog.String("path", v.Path),
		slog.String("host", v.Host),
		slog.String("request_id", v.ReqID),
		slog.String("client_ip", cmp.Or(GetClientIP(r.Context()), v.ClientIP)),
		slog.String("user_agent", v.UserAgent),
		slog.String("referer", v.Referer),
		slog.Int("status", v.StatusCode),
		slog.Int64("duration_ms", v.DurationMs),
		slog.Uint64("resp_size_bytes", v.RespSizeBytes),
	)

	level := slog.LevelInfo
	if v.Err != nil {
		level = slog.LevelError
		attrs = append(attrs, slog.String("error", v.Err.Error()))
	}

	slog.LogAttrs(r.Context(), level, v.Method+" "+v.Path, attrs...)
}

// Logger logs each request after the handler returns. Register ReqID before it.
// ClientIPFunc defaults to LoggerClientIPRemoteAddr; a ClientIP from context
// takes priority. Errors use the pbd.Problem status or 500; nil LogFunc is a no-op.
func Logger(cfg LoggerCfg) httpx.Middleware {
	clientIP := cfg.ClientIPFunc
	if clientIP == nil {
		clientIP = LoggerClientIPRemoteAddr()
	}

	return func(next httpx.HandlerFunc) httpx.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) error {
			start := time.Now()
			rec := &logResponseWriter{ResponseWriter: w}

			err := next(rec, r)

			status := rec.status
			if status == 0 {
				status = http.StatusOK
				if err != nil {
					status = statusForError(err)
				}
			}

			if cfg.LogFunc != nil {
				cfg.LogFunc(r, LogValues{
					ReqID:         GetReqID(r.Context()),
					Method:        r.Method,
					Proto:         r.Proto,
					Path:          r.URL.Path,
					Host:          r.Host,
					StatusCode:    status,
					DurationMs:    time.Since(start).Milliseconds(),
					UserAgent:     r.UserAgent(),
					Referer:       r.Referer(),
					ClientIP:      cmp.Or(GetClientIP(r.Context()), clientIP(r)),
					RespSizeBytes: rec.size,
					Err:           err,
				})
			}

			return err
		}
	}
}

func statusForError(err error) int {
	if problem, ok := errors.AsType[pbd.Problem](err); ok {
		return problem.Status
	}

	return http.StatusInternalServerError
}

type logResponseWriter struct {
	http.ResponseWriter

	status int
	size   uint64
}

func (w *logResponseWriter) WriteHeader(status int) {
	if status >= 100 && status < 200 {
		w.ResponseWriter.WriteHeader(status)
		return
	}

	if w.status == 0 {
		w.status = status
	}

	w.ResponseWriter.WriteHeader(status)
}

func (w *logResponseWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}

	n, err := w.ResponseWriter.Write(p)
	w.size += uint64(n)

	return n, err
}

func (w *logResponseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
