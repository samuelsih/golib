package oas

import (
	"context"
	"net/http"
	"net/textproto"
	"strconv"
	"time"
)

var _ context.Context = (*Ctx[any])(nil)

// CtxNoData is the handler context for routes without a request body.
type CtxNoData = Ctx[struct{}]

// Ctx is the handler context.
type Ctx[T any] struct {
	w    http.ResponseWriter
	r    *http.Request
	data T
}

func (c Ctx[_]) W() http.ResponseWriter {
	return c.w
}

func (c Ctx[_]) R() *http.Request {
	return c.r
}

func (c Ctx[_]) SetCookie(cookie http.Cookie) {
	http.SetCookie(c.w, &cookie)
}

func (c Ctx[_]) SetHeader(name, value string) {
	h := c.w.Header()
	key := textproto.CanonicalMIMEHeaderKey(name)

	if vs, ok := h[key]; ok && len(vs) > 0 {
		vs[0] = value
		h[key] = vs[:1]
		return
	}

	h[key] = []string{value}
}

func (c Ctx[_]) SetHeaderBool(name string, value bool) {
	c.SetHeader(name, strconv.FormatBool(value))
}

func (c Ctx[_]) SetHeaderInt32(name string, value int32) {
	c.SetHeader(name, strconv.FormatInt(int64(value), 10))
}

func (c Ctx[_]) SetHeaderInt64(name string, value int64) {
	c.SetHeader(name, strconv.FormatInt(value, 10))
}

func (c Ctx[T]) Data() T {
	return c.data
}

func (c Ctx[T]) Deadline() (time.Time, bool) {
	return c.Context().Deadline()
}

func (c Ctx[T]) Done() <-chan struct{} {
	return c.Context().Done()
}

func (c Ctx[T]) Err() error {
	return c.Context().Err()
}

func (c Ctx[T]) Value(key any) any {
	return c.Context().Value(key)
}

func (c Ctx[T]) Context() context.Context {
	return c.r.Context()
}
