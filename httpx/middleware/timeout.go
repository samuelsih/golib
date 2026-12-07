package middleware

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/samuelsih/golib/httpx"
	"github.com/samuelsih/golib/httpx/pbd"
)

type ctxKeyTimeout int

// TimeoutResetKey is the context key that holds the function for resetting the
// active timeout.
const TimeoutResetKey ctxKeyTimeout = 0

var ErrTimeout = errors.New("timeout occured")

// TimeoutCfg configures the timeout middleware.
type TimeoutCfg struct {
	OnError func(http.ResponseWriter, *http.Request) error
}

// DefaultTimeoutCfg returns a config that writes an RFC 9457 504 response.
func DefaultTimeoutCfg() TimeoutCfg {
	return TimeoutCfg{
		OnError: func(w http.ResponseWriter, _ *http.Request) error {
			return pbd.New(http.StatusGatewayTimeout).Write(w)
		},
	}
}

// Timeout sets a timeout on the request context. Nested Timeout middlewares
// reset the existing timeout instead of creating a child deadline, so they can
// both extend and shorten it.
func Timeout(d time.Duration, cfg TimeoutCfg) httpx.Middleware {
	if cfg.OnError == nil {
		cfg = DefaultTimeoutCfg()
	}

	return func(next httpx.HandlerFunc) httpx.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) error {
			if reset, ok := r.Context().Value(TimeoutResetKey).(resetFunc); ok {
				reset(d)
				return next(w, r)
			}

			ctx, cancel, reset := withTimeoutCtx(r.Context(), d)
			defer cancel()

			ctx = context.WithValue(ctx, TimeoutResetKey, reset)
			r = r.WithContext(ctx)

			err := next(w, r)
			cancel()

			if errors.Is(context.Cause(ctx), ErrTimeout) {
				return cfg.OnError(w, r)
			}

			return err
		}
	}
}

type timeoutCtx struct {
	context.Context
}

func (ctx *timeoutCtx) Err() error {
	if errors.Is(context.Cause(ctx.Context), ErrTimeout) {
		return context.DeadlineExceeded
	}

	return ctx.Context.Err()
}

type resetFunc func(time.Duration)

func withTimeoutCtx(parent context.Context, timeout time.Duration) (context.Context, func(), resetFunc) {
	parent, parentCancel := context.WithCancelCause(parent)

	timer := time.AfterFunc(timeout, func() {
		parentCancel(ErrTimeout)
	})

	cancel := func() {
		timer.Stop()
		parentCancel(nil)
	}

	reset := func(timeout time.Duration) {
		if parent.Err() == nil {
			timer.Reset(timeout)
		}
	}

	return &timeoutCtx{parent}, cancel, reset
}
