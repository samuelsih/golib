package oas

import (
	"context"
	"fmt"
	"net/http"
	"time"
	"uuid"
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

func (c Ctx[_]) SetRespHeader(name, value string) {
	SetRespHeader(c.w, name, value)
}

func (c Ctx[_]) SetRespHeaderBool(name string, value bool) {
	SetRespHeaderBool(c.w, name, value)
}

func (c Ctx[_]) SetRespHeaderInt32(name string, value int32) {
	SetRespHeaderInt32(c.w, name, value)
}

func (c Ctx[_]) SetRespHeaderInt64(name string, value int64) {
	SetRespHeaderInt64(c.w, name, value)
}

func (c Ctx[_]) SetRespHeaderStringer(name string, value fmt.Stringer) {
	SetRespHeaderStringer(c.w, name, value)
}

func (c Ctx[_]) SetRespHeaderUUID(name string, value uuid.UUID) {
	SetRespHeaderUUID(c.w, name, value)
}

func (c Ctx[_]) GetRespHeader(name string) string {
	return GetRespHeader(c.w, name)
}

func (c Ctx[_]) GetRespHeaderBool(name string) (bool, error) {
	return GetRespHeaderBool(c.w, name)
}

func (c Ctx[_]) GetRespHeaderInt(name string) (int, error) {
	return GetRespHeaderInt(c.w, name)
}

func (c Ctx[_]) GetRespHeaderInt32(name string) (int32, error) {
	return GetRespHeaderInt32(c.w, name)
}

func (c Ctx[_]) GetRespHeaderInt64(name string) (int64, error) {
	return GetRespHeaderInt64(c.w, name)
}

func (c Ctx[_]) GetRespHeaderUUID(name string) (uuid.UUID, error) {
	return GetRespHeaderUUID(c.w, name)
}

func (c Ctx[_]) SetReqHeader(name, value string) {
	SetReqHeader(c.r, name, value)
}

func (c Ctx[_]) SetReqHeaderBool(name string, value bool) {
	SetReqHeaderBool(c.r, name, value)
}

func (c Ctx[_]) SetReqHeaderInt32(name string, value int32) {
	SetReqHeaderInt32(c.r, name, value)
}

func (c Ctx[_]) SetReqHeaderInt64(name string, value int64) {
	SetReqHeaderInt64(c.r, name, value)
}

func (c Ctx[_]) SetReqHeaderStringer(name string, value fmt.Stringer) {
	SetReqHeaderStringer(c.r, name, value)
}

func (c Ctx[_]) SetReqHeaderUUID(name string, value uuid.UUID) {
	SetReqHeaderUUID(c.r, name, value)
}

func (c Ctx[_]) GetReqHeader(name string) string {
	return GetReqHeader(c.r, name)
}

func (c Ctx[_]) GetReqHeaderBool(name string) (bool, error) {
	return GetReqHeaderBool(c.r, name)
}

func (c Ctx[_]) GetReqHeaderInt(name string) (int, error) {
	return GetReqHeaderInt(c.r, name)
}

func (c Ctx[_]) GetReqHeaderInt32(name string) (int32, error) {
	return GetReqHeaderInt32(c.r, name)
}

func (c Ctx[_]) GetReqHeaderInt64(name string) (int64, error) {
	return GetReqHeaderInt64(c.r, name)
}

func (c Ctx[_]) GetReqHeaderUUID(name string) (uuid.UUID, error) {
	return GetReqHeaderUUID(c.r, name)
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

func (c Ctx[T]) WriteStatus(status int) {
	c.w.WriteHeader(status)
}

func (c Ctx[_]) QueryParam(name string) string {
	return QueryParam(c.r, name)
}

func (c Ctx[_]) QueryParamBool(name string) (bool, error) {
	return QueryParamBool(c.r, name)
}

func (c Ctx[_]) QueryParamInt(name string) (int, error) {
	return QueryParamInt(c.r, name)
}

func (c Ctx[_]) QueryParamInt32(name string) (int32, error) {
	return QueryParamInt32(c.r, name)
}

func (c Ctx[_]) QueryParamInt64(name string) (int64, error) {
	return QueryParamInt64(c.r, name)
}

func (c Ctx[_]) QueryParamUUID(name string) (uuid.UUID, error) {
	return QueryParamUUID(c.r, name)
}

func (c Ctx[_]) FormValue(name string) string {
	return FormValue(c.r, name)
}

func (c Ctx[_]) FormValueBool(name string) (bool, error) {
	return FormValueBool(c.r, name)
}

func (c Ctx[_]) FormValueInt(name string) (int, error) {
	return FormValueInt(c.r, name)
}

func (c Ctx[_]) FormValueInt32(name string) (int32, error) {
	return FormValueInt32(c.r, name)
}

func (c Ctx[_]) FormValueInt64(name string) (int64, error) {
	return FormValueInt64(c.r, name)
}

func (c Ctx[_]) FormValueUUID(name string) (uuid.UUID, error) {
	return FormValueUUID(c.r, name)
}

func (c Ctx[_]) Cookie(name string) string {
	return Cookie(c.r, name)
}

func (c Ctx[_]) CookieBool(name string) (bool, error) {
	return CookieBool(c.r, name)
}

func (c Ctx[_]) CookieInt(name string) (int, error) {
	return CookieInt(c.r, name)
}

func (c Ctx[_]) CookieInt32(name string) (int32, error) {
	return CookieInt32(c.r, name)
}

func (c Ctx[_]) CookieInt64(name string) (int64, error) {
	return CookieInt64(c.r, name)
}

func (c Ctx[_]) CookieUUID(name string) (uuid.UUID, error) {
	return CookieUUID(c.r, name)
}
