package websrv

import (
	"context"
	"fmt"
	"net/http"
	"time"
	"uuid"

	"github.com/samuelsih/golib/httpx"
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
	httpx.SetRespHeader(c.w, name, value)
}

func (c Ctx[_]) SetRespHeaderBool(name string, value bool) {
	httpx.SetRespHeaderBool(c.w, name, value)
}

func (c Ctx[_]) SetRespHeaderInt32(name string, value int32) {
	httpx.SetRespHeaderInt32(c.w, name, value)
}

func (c Ctx[_]) SetRespHeaderInt64(name string, value int64) {
	httpx.SetRespHeaderInt64(c.w, name, value)
}

func (c Ctx[_]) SetRespHeaderUint(name string, value uint) {
	httpx.SetRespHeaderUint(c.w, name, value)
}

func (c Ctx[_]) SetRespHeaderFloat32(name string, value float32) {
	httpx.SetRespHeaderFloat32(c.w, name, value)
}

func (c Ctx[_]) SetRespHeaderFloat64(name string, value float64) {
	httpx.SetRespHeaderFloat64(c.w, name, value)
}

func (c Ctx[_]) SetRespHeaderUint32(name string, value uint32) {
	httpx.SetRespHeaderUint32(c.w, name, value)
}

func (c Ctx[_]) SetRespHeaderUint64(name string, value uint64) {
	httpx.SetRespHeaderUint64(c.w, name, value)
}

func (c Ctx[_]) SetRespHeaderStringer(name string, value fmt.Stringer) {
	httpx.SetRespHeaderStringer(c.w, name, value)
}

func (c Ctx[_]) SetRespHeaderUUID(name string, value uuid.UUID) {
	httpx.SetRespHeaderUUID(c.w, name, value)
}

func (c Ctx[_]) GetRespHeader(name string) string {
	return httpx.GetRespHeader(c.w, name)
}

func (c Ctx[_]) GetRespHeaderBool(name string) (bool, error) {
	return httpx.GetRespHeaderBool(c.w, name)
}

func (c Ctx[_]) GetRespHeaderInt(name string) (int, error) {
	return httpx.GetRespHeaderInt(c.w, name)
}

func (c Ctx[_]) GetRespHeaderInt32(name string) (int32, error) {
	return httpx.GetRespHeaderInt32(c.w, name)
}

func (c Ctx[_]) GetRespHeaderInt64(name string) (int64, error) {
	return httpx.GetRespHeaderInt64(c.w, name)
}

func (c Ctx[_]) GetRespHeaderUint(name string) (uint, error) {
	return httpx.GetRespHeaderUint(c.w, name)
}

func (c Ctx[_]) GetRespHeaderFloat32(name string) (float32, error) {
	return httpx.GetRespHeaderFloat32(c.w, name)
}

func (c Ctx[_]) GetRespHeaderFloat64(name string) (float64, error) {
	return httpx.GetRespHeaderFloat64(c.w, name)
}

func (c Ctx[_]) GetRespHeaderUint32(name string) (uint32, error) {
	return httpx.GetRespHeaderUint32(c.w, name)
}

func (c Ctx[_]) GetRespHeaderUint64(name string) (uint64, error) {
	return httpx.GetRespHeaderUint64(c.w, name)
}

func (c Ctx[_]) GetRespHeaderUUID(name string) (uuid.UUID, error) {
	return httpx.GetRespHeaderUUID(c.w, name)
}

func (c Ctx[_]) SetReqHeader(name, value string) {
	httpx.SetReqHeader(c.r, name, value)
}

func (c Ctx[_]) SetReqHeaderBool(name string, value bool) {
	httpx.SetReqHeaderBool(c.r, name, value)
}

func (c Ctx[_]) SetReqHeaderInt32(name string, value int32) {
	httpx.SetReqHeaderInt32(c.r, name, value)
}

func (c Ctx[_]) SetReqHeaderInt64(name string, value int64) {
	httpx.SetReqHeaderInt64(c.r, name, value)
}

func (c Ctx[_]) SetReqHeaderUint(name string, value uint) {
	httpx.SetReqHeaderUint(c.r, name, value)
}

func (c Ctx[_]) SetReqHeaderFloat32(name string, value float32) {
	httpx.SetReqHeaderFloat32(c.r, name, value)
}

func (c Ctx[_]) SetReqHeaderFloat64(name string, value float64) {
	httpx.SetReqHeaderFloat64(c.r, name, value)
}

func (c Ctx[_]) SetReqHeaderUint32(name string, value uint32) {
	httpx.SetReqHeaderUint32(c.r, name, value)
}

func (c Ctx[_]) SetReqHeaderUint64(name string, value uint64) {
	httpx.SetReqHeaderUint64(c.r, name, value)
}

func (c Ctx[_]) SetReqHeaderStringer(name string, value fmt.Stringer) {
	httpx.SetReqHeaderStringer(c.r, name, value)
}

func (c Ctx[_]) SetReqHeaderUUID(name string, value uuid.UUID) {
	httpx.SetReqHeaderUUID(c.r, name, value)
}

func (c Ctx[_]) GetReqHeader(name string) string {
	return httpx.GetReqHeader(c.r, name)
}

func (c Ctx[_]) GetReqHeaderBool(name string) (bool, error) {
	return httpx.GetReqHeaderBool(c.r, name)
}

func (c Ctx[_]) GetReqHeaderInt(name string) (int, error) {
	return httpx.GetReqHeaderInt(c.r, name)
}

func (c Ctx[_]) GetReqHeaderInt32(name string) (int32, error) {
	return httpx.GetReqHeaderInt32(c.r, name)
}

func (c Ctx[_]) GetReqHeaderInt64(name string) (int64, error) {
	return httpx.GetReqHeaderInt64(c.r, name)
}

func (c Ctx[_]) GetReqHeaderUint(name string) (uint, error) {
	return httpx.GetReqHeaderUint(c.r, name)
}

func (c Ctx[_]) GetReqHeaderFloat32(name string) (float32, error) {
	return httpx.GetReqHeaderFloat32(c.r, name)
}

func (c Ctx[_]) GetReqHeaderFloat64(name string) (float64, error) {
	return httpx.GetReqHeaderFloat64(c.r, name)
}

func (c Ctx[_]) GetReqHeaderUint32(name string) (uint32, error) {
	return httpx.GetReqHeaderUint32(c.r, name)
}

func (c Ctx[_]) GetReqHeaderUint64(name string) (uint64, error) {
	return httpx.GetReqHeaderUint64(c.r, name)
}

func (c Ctx[_]) GetReqHeaderUUID(name string) (uuid.UUID, error) {
	return httpx.GetReqHeaderUUID(c.r, name)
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
	return httpx.PathValueUint(c.r, name)
}

func (c Ctx[_]) PathValueFloat32(name string) (float32, error) {
	return httpx.PathValueFloat32(c.r, name)
}

func (c Ctx[_]) PathValueFloat64(name string) (float64, error) {
	return httpx.PathValueFloat64(c.r, name)
}

func (c Ctx[_]) PathValueUint32(name string) (uint32, error) {
	return httpx.PathValueUint32(c.r, name)
}

func (c Ctx[_]) PathValueUint64(name string) (uint64, error) {
	return httpx.PathValueUint64(c.r, name)
}

func (c Ctx[_]) QueryParam(name string) string {
	return httpx.QueryParam(c.r, name)
}

func (c Ctx[_]) QueryParamBool(name string) (bool, error) {
	return httpx.QueryParamBool(c.r, name)
}

func (c Ctx[_]) QueryParamInt(name string) (int, error) {
	return httpx.QueryParamInt(c.r, name)
}

func (c Ctx[_]) QueryParamInt32(name string) (int32, error) {
	return httpx.QueryParamInt32(c.r, name)
}

func (c Ctx[_]) QueryParamInt64(name string) (int64, error) {
	return httpx.QueryParamInt64(c.r, name)
}

func (c Ctx[_]) QueryParamUint(name string) (uint, error) {
	return httpx.QueryParamUint(c.r, name)
}

func (c Ctx[_]) QueryParamFloat32(name string) (float32, error) {
	return httpx.QueryParamFloat32(c.r, name)
}

func (c Ctx[_]) QueryParamFloat64(name string) (float64, error) {
	return httpx.QueryParamFloat64(c.r, name)
}

func (c Ctx[_]) QueryParamUint32(name string) (uint32, error) {
	return httpx.QueryParamUint32(c.r, name)
}

func (c Ctx[_]) QueryParamUint64(name string) (uint64, error) {
	return httpx.QueryParamUint64(c.r, name)
}

func (c Ctx[_]) QueryParamUUID(name string) (uuid.UUID, error) {
	return httpx.QueryParamUUID(c.r, name)
}

func (c Ctx[_]) FormValue(name string) string {
	return httpx.FormValue(c.r, name)
}

func (c Ctx[_]) FormValueBool(name string) (bool, error) {
	return httpx.FormValueBool(c.r, name)
}

func (c Ctx[_]) FormValueInt(name string) (int, error) {
	return httpx.FormValueInt(c.r, name)
}

func (c Ctx[_]) FormValueInt32(name string) (int32, error) {
	return httpx.FormValueInt32(c.r, name)
}

func (c Ctx[_]) FormValueInt64(name string) (int64, error) {
	return httpx.FormValueInt64(c.r, name)
}

func (c Ctx[_]) FormValueUint(name string) (uint, error) {
	return httpx.FormValueUint(c.r, name)
}

func (c Ctx[_]) FormValueFloat32(name string) (float32, error) {
	return httpx.FormValueFloat32(c.r, name)
}

func (c Ctx[_]) FormValueFloat64(name string) (float64, error) {
	return httpx.FormValueFloat64(c.r, name)
}

func (c Ctx[_]) FormValueUint32(name string) (uint32, error) {
	return httpx.FormValueUint32(c.r, name)
}

func (c Ctx[_]) FormValueUint64(name string) (uint64, error) {
	return httpx.FormValueUint64(c.r, name)
}

func (c Ctx[_]) FormValueUUID(name string) (uuid.UUID, error) {
	return httpx.FormValueUUID(c.r, name)
}

func (c Ctx[_]) Cookie(name string) string {
	return httpx.Cookie(c.r, name)
}

func (c Ctx[_]) CookieBool(name string) (bool, error) {
	return httpx.CookieBool(c.r, name)
}

func (c Ctx[_]) CookieInt(name string) (int, error) {
	return httpx.CookieInt(c.r, name)
}

func (c Ctx[_]) CookieInt32(name string) (int32, error) {
	return httpx.CookieInt32(c.r, name)
}

func (c Ctx[_]) CookieInt64(name string) (int64, error) {
	return httpx.CookieInt64(c.r, name)
}

func (c Ctx[_]) CookieUint(name string) (uint, error) {
	return httpx.CookieUint(c.r, name)
}

func (c Ctx[_]) CookieFloat32(name string) (float32, error) {
	return httpx.CookieFloat32(c.r, name)
}

func (c Ctx[_]) CookieFloat64(name string) (float64, error) {
	return httpx.CookieFloat64(c.r, name)
}

func (c Ctx[_]) CookieUint32(name string) (uint32, error) {
	return httpx.CookieUint32(c.r, name)
}

func (c Ctx[_]) CookieUint64(name string) (uint64, error) {
	return httpx.CookieUint64(c.r, name)
}

func (c Ctx[_]) CookieUUID(name string) (uuid.UUID, error) {
	return httpx.CookieUUID(c.r, name)
}
