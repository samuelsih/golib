package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/samuelsih/golib/assert"
	"github.com/samuelsih/golib/httpx"
)

func TestTimeoutCompletesBeforeDeadline(t *testing.T) {
	onErrorCalled := false

	middleware := Timeout(time.Second, TimeoutCfg{
		OnError: func(http.ResponseWriter, *http.Request) error {
			onErrorCalled = true
			return nil
		},
	})

	handler := middleware(func(http.ResponseWriter, *http.Request) error {
		return nil
	})

	err := handler(httptest.NewRecorder(), timeoutRequest(t))

	assert.NoError(t, err)
	assert.False(t, onErrorCalled)
}

func TestTimeoutExpires(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var (
			ctxErr        error
			onErrorCalled bool
		)

		middleware := Timeout(20*time.Millisecond, TimeoutCfg{
			OnError: func(w http.ResponseWriter, _ *http.Request) error {
				onErrorCalled = true
				w.WriteHeader(http.StatusGatewayTimeout)
				return nil
			},
		})

		handler := middleware(func(_ http.ResponseWriter, r *http.Request) error {
			<-r.Context().Done()
			ctxErr = r.Context().Err()
			return nil
		})

		rec := httptest.NewRecorder()

		err := handler(rec, timeoutRequest(t))

		assert.NoError(t, err)
		assert.True(t, onErrorCalled)
		assert.Equal(t, rec.Code, http.StatusGatewayTimeout)
		assert.ErrorIs(t, ctxErr, context.DeadlineExceeded)
	})
}

func TestTimeoutReturnsOnError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		wantErr := errors.New("timeout")

		middleware := Timeout(20*time.Millisecond, TimeoutCfg{
			OnError: func(http.ResponseWriter, *http.Request) error {
				return wantErr
			},
		})

		handler := middleware(func(_ http.ResponseWriter, r *http.Request) error {
			<-r.Context().Done()
			return nil
		})

		err := handler(httptest.NewRecorder(), timeoutRequest(t))

		assert.ErrorIs(t, err, wantErr)
	})
}

func TestTimeoutCancelsContextAfterHandler(t *testing.T) {
	var ctx context.Context

	middleware := Timeout(time.Second, TimeoutCfg{
		OnError: func(http.ResponseWriter, *http.Request) error {
			return nil
		},
	})

	handler := middleware(func(_ http.ResponseWriter, r *http.Request) error {
		ctx = r.Context()
		return nil
	})

	err := handler(httptest.NewRecorder(), timeoutRequest(t))

	assert.NoError(t, err)
	assert.ErrorIs(t, ctx.Err(), context.Canceled)
}

func TestTimeoutResetsExistingTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var (
			outerErr bool
			ctxErr   error
		)

		outer := Timeout(20*time.Millisecond, TimeoutCfg{
			OnError: func(http.ResponseWriter, *http.Request) error {
				outerErr = true
				return nil
			},
		})
		inner := Timeout(time.Second, TimeoutCfg{})

		handler := outer(inner(func(_ http.ResponseWriter, r *http.Request) error {
			time.Sleep(100 * time.Millisecond)
			ctxErr = r.Context().Err()
			return nil
		}))

		err := handler(httptest.NewRecorder(), timeoutRequest(t))

		assert.NoError(t, err)
		assert.Nil(t, ctxErr)
		assert.False(t, outerErr)
	})
}

func TestTimeoutResetShortensExistingTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var (
			outerCalls int
			innerCalls int
		)

		outer := Timeout(time.Second, TimeoutCfg{
			OnError: func(http.ResponseWriter, *http.Request) error {
				outerCalls++
				return nil
			},
		})
		inner := Timeout(20*time.Millisecond, TimeoutCfg{
			OnError: func(http.ResponseWriter, *http.Request) error {
				innerCalls++
				return nil
			},
		})

		handler := outer(inner(func(_ http.ResponseWriter, r *http.Request) error {
			<-r.Context().Done()
			return nil
		}))

		err := handler(httptest.NewRecorder(), timeoutRequest(t))

		assert.NoError(t, err)
		assert.Equal(t, outerCalls, 1)
		assert.Equal(t, innerCalls, 0)
	})
}

func TestTimeoutNestedGroups(t *testing.T) {
	t.Run("subgroup extends timeout", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var (
				outerErr bool
				ctxErr   error
			)

			router := httpx.NewRouter()
			router.Group(func(r *httpx.Router) {
				r.Use(Timeout(20*time.Millisecond, TimeoutCfg{
					OnError: func(http.ResponseWriter, *http.Request) error {
						outerErr = true
						return nil
					},
				}))

				r.Group(func(r *httpx.Router) {
					r.Use(Timeout(time.Second, TimeoutCfg{}))
					r.Get("/inner", func(_ http.ResponseWriter, req *http.Request) error {
						time.Sleep(100 * time.Millisecond)
						ctxErr = req.Context().Err()
						return nil
					})
				})
			})

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/inner", nil)
			router.ServeHTTP(httptest.NewRecorder(), req)

			assert.Nil(t, ctxErr)
			assert.False(t, outerErr)
		})
	})

	t.Run("subgroup shortens timeout", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var (
				outerCalls int
				innerCalls int
			)

			router := httpx.NewRouter()
			router.Group(func(r *httpx.Router) {
				r.Use(Timeout(time.Second, TimeoutCfg{
					OnError: func(w http.ResponseWriter, _ *http.Request) error {
						outerCalls++
						w.WriteHeader(http.StatusGatewayTimeout)
						return nil
					},
				}))

				r.Group(func(r *httpx.Router) {
					r.Use(Timeout(20*time.Millisecond, TimeoutCfg{
						OnError: func(http.ResponseWriter, *http.Request) error {
							innerCalls++
							return nil
						},
					}))
					r.Get("/inner", func(_ http.ResponseWriter, req *http.Request) error {
						select {
						case <-req.Context().Done():
							return nil
						case <-time.After(200 * time.Millisecond):
							return errors.New("timeout was not shortened")
						}
					})
				})
			})

			rec := httptest.NewRecorder()
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/inner", nil)
			router.ServeHTTP(rec, req)

			assert.Equal(t, outerCalls, 1)
			assert.Equal(t, innerCalls, 0)
			assert.Equal(t, rec.Code, http.StatusGatewayTimeout)
		})
	})
}

func TestTimeoutWithRouter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		router := httpx.NewRouter()
		router.Use(Timeout(20*time.Millisecond, TimeoutCfg{}))
		router.Get("/", func(_ http.ResponseWriter, r *http.Request) error {
			<-r.Context().Done()
			return nil
		})

		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
		router.ServeHTTP(rec, req)

		assert.Equal(t, rec.Code, http.StatusGatewayTimeout)
	})
}

func timeoutRequest(t *testing.T) *http.Request {
	t.Helper()

	return httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
}
