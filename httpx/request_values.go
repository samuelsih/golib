package httpx

import (
	"fmt"
	"net/http"
	"net/textproto"
	"strconv"
	"time"
	"uuid"
)

func PathValue(r *http.Request, name string) string {
	return r.PathValue(name)
}

func PathValueBool(r *http.Request, name string) (bool, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return false, nil
	}

	return strconv.ParseBool(raw)
}

func PathValueInt(r *http.Request, name string) (int, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return 0, nil
	}

	return strconv.Atoi(raw)
}

func PathValueInt8(r *http.Request, name string) (int8, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 8)
	if err != nil {
		return 0, err
	}

	return int8(v), nil
}

func PathValueInt16(r *http.Request, name string) (int16, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 16)
	if err != nil {
		return 0, err
	}

	return int16(v), nil
}

func PathValueInt32(r *http.Request, name string) (int32, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return 0, err
	}

	return int32(v), nil
}

func PathValueInt64(r *http.Request, name string) (int64, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return 0, nil
	}

	return strconv.ParseInt(raw, 10, 64)
}

func PathValueTime(r *http.Request, name, format string) (time.Time, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return time.Time{}, nil
	}

	return time.Parse(format, raw)
}

func PathValueUint(r *http.Request, name string) (uint, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, strconv.IntSize)
	if err != nil {
		return 0, err
	}

	return uint(v), nil
}

func PathValueUint8(r *http.Request, name string) (uint8, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 8)
	if err != nil {
		return 0, err
	}

	return uint8(v), nil
}

func PathValueUint16(r *http.Request, name string) (uint16, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 16)
	if err != nil {
		return 0, err
	}

	return uint16(v), nil
}

func PathValueFloat32(r *http.Request, name string) (float32, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseFloat(raw, 32)
	if err != nil {
		return 0, err
	}

	return float32(v), nil
}

func PathValueFloat64(r *http.Request, name string) (float64, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return 0, nil
	}

	return strconv.ParseFloat(raw, 64)
}

func PathValueUint32(r *http.Request, name string) (uint32, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		return 0, err
	}

	return uint32(v), nil
}

func PathValueUint64(r *http.Request, name string) (uint64, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return 0, nil
	}

	return strconv.ParseUint(raw, 10, 64)
}

func PathValueUUID(r *http.Request, name string) (uuid.UUID, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return uuid.Nil(), nil
	}

	return uuid.Parse(raw)
}

func QueryParam(r *http.Request, name string) string {
	return r.URL.Query().Get(name)
}

func QueryParamBool(r *http.Request, name string) (bool, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return false, nil
	}

	return strconv.ParseBool(raw)
}

func QueryParamInt(r *http.Request, name string) (int, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return 0, nil
	}

	return strconv.Atoi(raw)
}

func QueryParamInt8(r *http.Request, name string) (int8, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 8)
	if err != nil {
		return 0, err
	}

	return int8(v), nil
}

func QueryParamInt16(r *http.Request, name string) (int16, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 16)
	if err != nil {
		return 0, err
	}

	return int16(v), nil
}

func QueryParamInt32(r *http.Request, name string) (int32, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return 0, err
	}

	return int32(v), nil
}

func QueryParamInt64(r *http.Request, name string) (int64, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return 0, nil
	}

	return strconv.ParseInt(raw, 10, 64)
}

func QueryParamUint(r *http.Request, name string) (uint, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, strconv.IntSize)
	if err != nil {
		return 0, err
	}

	return uint(v), nil
}

func QueryParamUint8(r *http.Request, name string) (uint8, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 8)
	if err != nil {
		return 0, err
	}

	return uint8(v), nil
}

func QueryParamUint16(r *http.Request, name string) (uint16, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 16)
	if err != nil {
		return 0, err
	}

	return uint16(v), nil
}

func QueryParamFloat32(r *http.Request, name string) (float32, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseFloat(raw, 32)
	if err != nil {
		return 0, err
	}

	return float32(v), nil
}

func QueryParamFloat64(r *http.Request, name string) (float64, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return 0, nil
	}

	return strconv.ParseFloat(raw, 64)
}

func QueryParamUint32(r *http.Request, name string) (uint32, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		return 0, err
	}

	return uint32(v), nil
}

func QueryParamUint64(r *http.Request, name string) (uint64, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return 0, nil
	}

	return strconv.ParseUint(raw, 10, 64)
}

func QueryParamUUID(r *http.Request, name string) (uuid.UUID, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return uuid.Nil(), nil
	}

	return uuid.Parse(raw)
}

func QueryParamTime(r *http.Request, name, format string) (time.Time, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return time.Time{}, nil
	}

	return time.Parse(format, raw)
}

func FormValue(r *http.Request, name string) string {
	v := r.FormValue(name)
	if v == "" {
		v = r.PostFormValue(name)
	}

	return v
}

func FormValueBool(r *http.Request, name string) (bool, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return false, nil
	}

	return strconv.ParseBool(raw)
}

func FormValueInt(r *http.Request, name string) (int, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return 0, nil
	}

	return strconv.Atoi(raw)
}

func FormValueInt8(r *http.Request, name string) (int8, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 8)
	if err != nil {
		return 0, err
	}

	return int8(v), nil
}

func FormValueInt16(r *http.Request, name string) (int16, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 16)
	if err != nil {
		return 0, err
	}

	return int16(v), nil
}

func FormValueInt32(r *http.Request, name string) (int32, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return 0, err
	}

	return int32(v), nil
}

func FormValueInt64(r *http.Request, name string) (int64, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return 0, nil
	}

	return strconv.ParseInt(raw, 10, 64)
}

func FormValueUint(r *http.Request, name string) (uint, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, strconv.IntSize)
	if err != nil {
		return 0, err
	}

	return uint(v), nil
}

func FormValueUint8(r *http.Request, name string) (uint8, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 8)
	if err != nil {
		return 0, err
	}

	return uint8(v), nil
}

func FormValueUint16(r *http.Request, name string) (uint16, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 16)
	if err != nil {
		return 0, err
	}

	return uint16(v), nil
}

func FormValueFloat32(r *http.Request, name string) (float32, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseFloat(raw, 32)
	if err != nil {
		return 0, err
	}

	return float32(v), nil
}

func FormValueFloat64(r *http.Request, name string) (float64, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return 0, nil
	}

	return strconv.ParseFloat(raw, 64)
}

func FormValueUint32(r *http.Request, name string) (uint32, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		return 0, err
	}

	return uint32(v), nil
}

func FormValueUint64(r *http.Request, name string) (uint64, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return 0, nil
	}

	return strconv.ParseUint(raw, 10, 64)
}

func FormValueUUID(r *http.Request, name string) (uuid.UUID, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return uuid.Nil(), nil
	}

	return uuid.Parse(raw)
}

func FormValueTime(r *http.Request, name, format string) (time.Time, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return time.Time{}, nil
	}

	return time.Parse(format, raw)
}

func Cookie(r *http.Request, name string) string {
	c, err := r.Cookie(name)
	if err != nil {
		return ""
	}

	return c.Value
}

func CookieBool(r *http.Request, name string) (bool, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return false, nil
	}

	return strconv.ParseBool(raw)
}

func CookieInt(r *http.Request, name string) (int, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return 0, nil
	}

	return strconv.Atoi(raw)
}

func CookieInt8(r *http.Request, name string) (int8, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 8)
	if err != nil {
		return 0, err
	}

	return int8(v), nil
}

func CookieInt16(r *http.Request, name string) (int16, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 16)
	if err != nil {
		return 0, err
	}

	return int16(v), nil
}

func CookieInt32(r *http.Request, name string) (int32, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return 0, err
	}

	return int32(v), nil
}

func CookieInt64(r *http.Request, name string) (int64, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return 0, nil
	}

	return strconv.ParseInt(raw, 10, 64)
}

func CookieUint(r *http.Request, name string) (uint, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, strconv.IntSize)
	if err != nil {
		return 0, err
	}

	return uint(v), nil
}

func CookieUint8(r *http.Request, name string) (uint8, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 8)
	if err != nil {
		return 0, err
	}

	return uint8(v), nil
}

func CookieUint16(r *http.Request, name string) (uint16, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 16)
	if err != nil {
		return 0, err
	}

	return uint16(v), nil
}

func CookieFloat32(r *http.Request, name string) (float32, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseFloat(raw, 32)
	if err != nil {
		return 0, err
	}

	return float32(v), nil
}

func CookieFloat64(r *http.Request, name string) (float64, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return 0, nil
	}

	return strconv.ParseFloat(raw, 64)
}

func CookieUint32(r *http.Request, name string) (uint32, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		return 0, err
	}

	return uint32(v), nil
}

func CookieUint64(r *http.Request, name string) (uint64, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return 0, nil
	}

	return strconv.ParseUint(raw, 10, 64)
}

func CookieUUID(r *http.Request, name string) (uuid.UUID, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return uuid.Nil(), nil
	}

	return uuid.Parse(raw)
}

func CookieTime(r *http.Request, name, format string) (time.Time, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return time.Time{}, nil
	}

	return time.Parse(format, raw)
}

func GetRespHeader(w http.ResponseWriter, name string) string {
	return w.Header().Get(name)
}

func GetRespHeaderBool(w http.ResponseWriter, name string) (bool, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return false, nil
	}

	return strconv.ParseBool(raw)
}

func GetRespHeaderInt(w http.ResponseWriter, name string) (int, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return 0, nil
	}

	return strconv.Atoi(raw)
}

func GetRespHeaderInt8(w http.ResponseWriter, name string) (int8, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 8)
	if err != nil {
		return 0, err
	}

	return int8(v), nil
}

func GetRespHeaderInt16(w http.ResponseWriter, name string) (int16, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 16)
	if err != nil {
		return 0, err
	}

	return int16(v), nil
}

func GetRespHeaderInt32(w http.ResponseWriter, name string) (int32, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return 0, err
	}

	return int32(v), nil
}

func GetRespHeaderInt64(w http.ResponseWriter, name string) (int64, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return 0, nil
	}

	return strconv.ParseInt(raw, 10, 64)
}

func GetRespHeaderUint(w http.ResponseWriter, name string) (uint, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, strconv.IntSize)
	if err != nil {
		return 0, err
	}

	return uint(v), nil
}

func GetRespHeaderUint8(w http.ResponseWriter, name string) (uint8, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 8)
	if err != nil {
		return 0, err
	}

	return uint8(v), nil
}

func GetRespHeaderUint16(w http.ResponseWriter, name string) (uint16, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 16)
	if err != nil {
		return 0, err
	}

	return uint16(v), nil
}

func GetRespHeaderFloat32(w http.ResponseWriter, name string) (float32, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseFloat(raw, 32)
	if err != nil {
		return 0, err
	}

	return float32(v), nil
}

func GetRespHeaderFloat64(w http.ResponseWriter, name string) (float64, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return 0, nil
	}

	return strconv.ParseFloat(raw, 64)
}

func GetRespHeaderUint32(w http.ResponseWriter, name string) (uint32, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		return 0, err
	}

	return uint32(v), nil
}

func GetRespHeaderUint64(w http.ResponseWriter, name string) (uint64, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return 0, nil
	}

	return strconv.ParseUint(raw, 10, 64)
}

func GetRespHeaderUUID(w http.ResponseWriter, name string) (uuid.UUID, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return uuid.Nil(), nil
	}

	return uuid.Parse(raw)
}

func GetRespHeaderTime(w http.ResponseWriter, name, format string) (time.Time, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return time.Time{}, nil
	}

	return time.Parse(format, raw)
}

func SetRespHeader(w http.ResponseWriter, name, value string) {
	setHeader(w.Header(), name, value)
}

func SetRespHeaderBool(w http.ResponseWriter, name string, value bool) {
	SetRespHeader(w, name, strconv.FormatBool(value))
}

func SetRespHeaderInt(w http.ResponseWriter, name string, value int) {
	SetRespHeader(w, name, strconv.Itoa(value))
}

func SetRespHeaderInt8(w http.ResponseWriter, name string, value int8) {
	SetRespHeader(w, name, strconv.FormatInt(int64(value), 10))
}

func SetRespHeaderInt16(w http.ResponseWriter, name string, value int16) {
	SetRespHeader(w, name, strconv.FormatInt(int64(value), 10))
}

func SetRespHeaderInt32(w http.ResponseWriter, name string, value int32) {
	SetRespHeader(w, name, strconv.FormatInt(int64(value), 10))
}

func SetRespHeaderInt64(w http.ResponseWriter, name string, value int64) {
	SetRespHeader(w, name, strconv.FormatInt(value, 10))
}

func SetRespHeaderUint(w http.ResponseWriter, name string, value uint) {
	SetRespHeader(w, name, strconv.FormatUint(uint64(value), 10))
}

func SetRespHeaderUint8(w http.ResponseWriter, name string, value uint8) {
	SetRespHeader(w, name, strconv.FormatUint(uint64(value), 10))
}

func SetRespHeaderUint16(w http.ResponseWriter, name string, value uint16) {
	SetRespHeader(w, name, strconv.FormatUint(uint64(value), 10))
}

func SetRespHeaderFloat32(w http.ResponseWriter, name string, value float32) {
	SetRespHeader(w, name, strconv.FormatFloat(float64(value), 'g', -1, 32))
}

func SetRespHeaderFloat64(w http.ResponseWriter, name string, value float64) {
	SetRespHeader(w, name, strconv.FormatFloat(value, 'g', -1, 64))
}

func SetRespHeaderUint32(w http.ResponseWriter, name string, value uint32) {
	SetRespHeader(w, name, strconv.FormatUint(uint64(value), 10))
}

func SetRespHeaderUint64(w http.ResponseWriter, name string, value uint64) {
	SetRespHeader(w, name, strconv.FormatUint(value, 10))
}

func SetRespHeaderTime(w http.ResponseWriter, name string, value time.Time, format string) {
	SetRespHeader(w, name, value.Format(format))
}

func SetRespHeaderStringer(w http.ResponseWriter, name string, value fmt.Stringer) {
	SetRespHeader(w, name, value.String())
}

func SetRespHeaderUUID(w http.ResponseWriter, name string, value uuid.UUID) {
	SetRespHeader(w, name, value.String())
}

func GetReqHeader(r *http.Request, name string) string {
	return r.Header.Get(name)
}

func GetReqHeaderBool(r *http.Request, name string) (bool, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return false, nil
	}

	return strconv.ParseBool(raw)
}

func GetReqHeaderInt(r *http.Request, name string) (int, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return 0, nil
	}

	return strconv.Atoi(raw)
}

func GetReqHeaderInt8(r *http.Request, name string) (int8, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 8)
	if err != nil {
		return 0, err
	}

	return int8(v), nil
}

func GetReqHeaderInt16(r *http.Request, name string) (int16, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 16)
	if err != nil {
		return 0, err
	}

	return int16(v), nil
}

func GetReqHeaderInt32(r *http.Request, name string) (int32, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return 0, err
	}

	return int32(v), nil
}

func GetReqHeaderInt64(r *http.Request, name string) (int64, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return 0, nil
	}

	return strconv.ParseInt(raw, 10, 64)
}

func GetReqHeaderUint(r *http.Request, name string) (uint, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, strconv.IntSize)
	if err != nil {
		return 0, err
	}

	return uint(v), nil
}

func GetReqHeaderUint8(r *http.Request, name string) (uint8, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 8)
	if err != nil {
		return 0, err
	}

	return uint8(v), nil
}

func GetReqHeaderUint16(r *http.Request, name string) (uint16, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 16)
	if err != nil {
		return 0, err
	}

	return uint16(v), nil
}

func GetReqHeaderFloat32(r *http.Request, name string) (float32, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseFloat(raw, 32)
	if err != nil {
		return 0, err
	}

	return float32(v), nil
}

func GetReqHeaderFloat64(r *http.Request, name string) (float64, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return 0, nil
	}

	return strconv.ParseFloat(raw, 64)
}

func GetReqHeaderUint32(r *http.Request, name string) (uint32, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		return 0, err
	}

	return uint32(v), nil
}

func GetReqHeaderUint64(r *http.Request, name string) (uint64, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return 0, nil
	}

	return strconv.ParseUint(raw, 10, 64)
}

func GetReqHeaderUUID(r *http.Request, name string) (uuid.UUID, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return uuid.Nil(), nil
	}

	return uuid.Parse(raw)
}

func GetReqHeaderTime(r *http.Request, name, format string) (time.Time, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return time.Time{}, nil
	}

	return time.Parse(format, raw)
}

func SetReqHeader(r *http.Request, name, value string) {
	setHeader(r.Header, name, value)
}

func SetReqHeaderBool(r *http.Request, name string, value bool) {
	SetReqHeader(r, name, strconv.FormatBool(value))
}

func SetReqHeaderInt(r *http.Request, name string, value int) {
	SetReqHeader(r, name, strconv.Itoa(value))
}

func SetReqHeaderInt8(r *http.Request, name string, value int8) {
	SetReqHeader(r, name, strconv.FormatInt(int64(value), 10))
}

func SetReqHeaderInt16(r *http.Request, name string, value int16) {
	SetReqHeader(r, name, strconv.FormatInt(int64(value), 10))
}

func SetReqHeaderInt32(r *http.Request, name string, value int32) {
	SetReqHeader(r, name, strconv.FormatInt(int64(value), 10))
}

func SetReqHeaderInt64(r *http.Request, name string, value int64) {
	SetReqHeader(r, name, strconv.FormatInt(value, 10))
}

func SetReqHeaderUint(r *http.Request, name string, value uint) {
	SetReqHeader(r, name, strconv.FormatUint(uint64(value), 10))
}

func SetReqHeaderUint8(r *http.Request, name string, value uint8) {
	SetReqHeader(r, name, strconv.FormatUint(uint64(value), 10))
}

func SetReqHeaderUint16(r *http.Request, name string, value uint16) {
	SetReqHeader(r, name, strconv.FormatUint(uint64(value), 10))
}

func SetReqHeaderFloat32(r *http.Request, name string, value float32) {
	SetReqHeader(r, name, strconv.FormatFloat(float64(value), 'g', -1, 32))
}

func SetReqHeaderFloat64(r *http.Request, name string, value float64) {
	SetReqHeader(r, name, strconv.FormatFloat(value, 'g', -1, 64))
}

func SetReqHeaderUint32(r *http.Request, name string, value uint32) {
	SetReqHeader(r, name, strconv.FormatUint(uint64(value), 10))
}

func SetReqHeaderUint64(r *http.Request, name string, value uint64) {
	SetReqHeader(r, name, strconv.FormatUint(value, 10))
}

func SetReqHeaderTime(r *http.Request, name string, value time.Time, format string) {
	SetReqHeader(r, name, value.Format(format))
}

func SetReqHeaderStringer(r *http.Request, name string, value fmt.Stringer) {
	SetReqHeader(r, name, value.String())
}

func SetReqHeaderUUID(r *http.Request, name string, value uuid.UUID) {
	SetReqHeader(r, name, value.String())
}

func setHeader(h http.Header, name, value string) {
	key := textproto.CanonicalMIMEHeaderKey(name)

	if vs, ok := h[key]; ok && len(vs) > 0 {
		vs[0] = value
		h[key] = vs[:1]
		return
	}

	h[key] = []string{value}
}
