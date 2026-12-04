package oas

import (
	"context"
	"fmt"
	"net/http"
	"time"
	"uuid"
)

// NoData use for http method operation that has no request spesific property.
type NoData struct{}

func (NoData) Transform(_ *http.Request) error {
	return nil
}

var _ context.Context = (*Ctx[any])(nil)

// CtxNoData is the handler context for routes without a request spesific property.
type CtxNoData = Ctx[NoData]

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

func (c Ctx[_]) SetRespHeaderUint(name string, value uint) {
	SetRespHeaderUint(c.w, name, value)
}

func (c Ctx[_]) SetRespHeaderFloat32(name string, value float32) {
	SetRespHeaderFloat32(c.w, name, value)
}

func (c Ctx[_]) SetRespHeaderFloat64(name string, value float64) {
	SetRespHeaderFloat64(c.w, name, value)
}

func (c Ctx[_]) SetRespHeaderUint32(name string, value uint32) {
	SetRespHeaderUint32(c.w, name, value)
}

func (c Ctx[_]) SetRespHeaderUint64(name string, value uint64) {
	SetRespHeaderUint64(c.w, name, value)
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

func (c Ctx[_]) GetRespHeaderUint(name string) (uint, error) {
	return GetRespHeaderUint(c.w, name)
}

func (c Ctx[_]) GetRespHeaderFloat32(name string) (float32, error) {
	return GetRespHeaderFloat32(c.w, name)
}

func (c Ctx[_]) GetRespHeaderFloat64(name string) (float64, error) {
	return GetRespHeaderFloat64(c.w, name)
}

func (c Ctx[_]) GetRespHeaderUint32(name string) (uint32, error) {
	return GetRespHeaderUint32(c.w, name)
}

func (c Ctx[_]) GetRespHeaderUint64(name string) (uint64, error) {
	return GetRespHeaderUint64(c.w, name)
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

func (c Ctx[_]) SetReqHeaderUint(name string, value uint) {
	SetReqHeaderUint(c.r, name, value)
}

func (c Ctx[_]) SetReqHeaderFloat32(name string, value float32) {
	SetReqHeaderFloat32(c.r, name, value)
}

func (c Ctx[_]) SetReqHeaderFloat64(name string, value float64) {
	SetReqHeaderFloat64(c.r, name, value)
}

func (c Ctx[_]) SetReqHeaderUint32(name string, value uint32) {
	SetReqHeaderUint32(c.r, name, value)
}

func (c Ctx[_]) SetReqHeaderUint64(name string, value uint64) {
	SetReqHeaderUint64(c.r, name, value)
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

func (c Ctx[_]) GetReqHeaderUint(name string) (uint, error) {
	return GetReqHeaderUint(c.r, name)
}

func (c Ctx[_]) GetReqHeaderFloat32(name string) (float32, error) {
	return GetReqHeaderFloat32(c.r, name)
}

func (c Ctx[_]) GetReqHeaderFloat64(name string) (float64, error) {
	return GetReqHeaderFloat64(c.r, name)
}

func (c Ctx[_]) GetReqHeaderUint32(name string) (uint32, error) {
	return GetReqHeaderUint32(c.r, name)
}

func (c Ctx[_]) GetReqHeaderUint64(name string) (uint64, error) {
	return GetReqHeaderUint64(c.r, name)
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

func (c Ctx[_]) PathValueUint(name string) (uint, error) {
	return PathValueUint(c.r, name)
}

func (c Ctx[_]) PathValueFloat32(name string) (float32, error) {
	return PathValueFloat32(c.r, name)
}

func (c Ctx[_]) PathValueFloat64(name string) (float64, error) {
	return PathValueFloat64(c.r, name)
}

func (c Ctx[_]) PathValueUint32(name string) (uint32, error) {
	return PathValueUint32(c.r, name)
}

func (c Ctx[_]) PathValueUint64(name string) (uint64, error) {
	return PathValueUint64(c.r, name)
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

func (c Ctx[_]) QueryParamUint(name string) (uint, error) {
	return QueryParamUint(c.r, name)
}

func (c Ctx[_]) QueryParamFloat32(name string) (float32, error) {
	return QueryParamFloat32(c.r, name)
}

func (c Ctx[_]) QueryParamFloat64(name string) (float64, error) {
	return QueryParamFloat64(c.r, name)
}

func (c Ctx[_]) QueryParamUint32(name string) (uint32, error) {
	return QueryParamUint32(c.r, name)
}

func (c Ctx[_]) QueryParamUint64(name string) (uint64, error) {
	return QueryParamUint64(c.r, name)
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

func (c Ctx[_]) FormValueUint(name string) (uint, error) {
	return FormValueUint(c.r, name)
}

func (c Ctx[_]) FormValueFloat32(name string) (float32, error) {
	return FormValueFloat32(c.r, name)
}

func (c Ctx[_]) FormValueFloat64(name string) (float64, error) {
	return FormValueFloat64(c.r, name)
}

func (c Ctx[_]) FormValueUint32(name string) (uint32, error) {
	return FormValueUint32(c.r, name)
}

func (c Ctx[_]) FormValueUint64(name string) (uint64, error) {
	return FormValueUint64(c.r, name)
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

func (c Ctx[_]) CookieUint(name string) (uint, error) {
	return CookieUint(c.r, name)
}

func (c Ctx[_]) CookieFloat32(name string) (float32, error) {
	return CookieFloat32(c.r, name)
}

func (c Ctx[_]) CookieFloat64(name string) (float64, error) {
	return CookieFloat64(c.r, name)
}

func (c Ctx[_]) CookieUint32(name string) (uint32, error) {
	return CookieUint32(c.r, name)
}

func (c Ctx[_]) CookieUint64(name string) (uint64, error) {
	return CookieUint64(c.r, name)
}

func (c Ctx[_]) CookieUUID(name string) (uuid.UUID, error) {
	return CookieUUID(c.r, name)
}
