package middleware

import (
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/samuelsih/golib/httpx"
	"github.com/samuelsih/golib/httpx/pbd"
)

type ctxKeyLimitRead int

// LimitReadKey is the context key for the request body limiter.
const LimitReadKey ctxKeyLimitRead = 0

// ReadLimitCfg configures the body limit middleware.
type ReadLimitCfg struct {
	OnError func(http.ResponseWriter, *http.Request) error
}

// DefaultReadLimitCfg returns a config that writes an RFC 9457 413 response.
func DefaultReadLimitCfg() ReadLimitCfg {
	return ReadLimitCfg{
		OnError: func(w http.ResponseWriter, _ *http.Request) error {
			return pbd.New(http.StatusRequestEntityTooLarge).Write(w)
		},
	}
}

// LimitRead limits the number of bytes read from the request body.
func LimitRead(size int64, cfg ReadLimitCfg) httpx.Middleware {
	if cfg.OnError == nil {
		cfg = DefaultReadLimitCfg()
	}

	return func(next httpx.HandlerFunc) httpx.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) error {
			limiter, ok := r.Context().Value(LimitReadKey).(*limitReader)
			if ok {
				limiter.limit = size
			} else {
				limiter = &limitReader{
					ReadCloser: r.Body,
					limit:      size,
				}

				r = r.WithContext(context.WithValue(r.Context(), LimitReadKey, limiter))
				r.Body = limiter
			}

			err := next(w, r)
			if _, ok := errors.AsType[*http.MaxBytesError](err); !ok {
				return err
			}

			return cfg.OnError(w, r)
		}
	}
}

type limitReader struct {
	io.ReadCloser

	limit int64 // maximum number of body bytes allowed
	read  int64 // bytes read so far, including at most one probe byte
	err   error // sticky error, returned by all later reads
}

func (r *limitReader) Read(p []byte) (int, error) {
	if r.err != nil {
		return 0, r.err
	}

	if len(p) == 0 {
		return 0, nil
	}

	remaining := r.limit - r.read
	if remaining < 0 {
		// The limit was lowered after this body was partly read.
		r.err = &http.MaxBytesError{Limit: r.limit}

		return 0, r.err
	}

	// Read at most one byte past the limit: that one byte is enough
	// to tell whether the body is larger than allowed.
	if int64(len(p)) > remaining {
		p = p[:remaining+1]
	}

	n, err := r.ReadCloser.Read(p)
	r.read += int64(n)

	if r.read <= r.limit {
		r.err = err
		return n, err
	}

	// The limit is exceeded. Return only the allowed bytes, then keep
	// returning the limit error on every later read.
	overflow := int(r.read - r.limit)
	r.err = &http.MaxBytesError{Limit: r.limit}

	return n - overflow, r.err
}
