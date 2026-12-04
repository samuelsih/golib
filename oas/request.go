package oas

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/textproto"
	"strconv"
	"time"
	"uuid"
)

// Transformer used by the request data struct to insert from the http.Request.
type Transformer interface {
	Transform(*http.Request) error
}

// JSONError is implemented by the structured errors returned by DecodeJSON.
// Use errors.As/errors.AsType to inspect a specific error type.
type JSONError interface {
	error
	Unwrap() error
}

// JSONEmptyError reports that the request body contained no JSON value.
type JSONEmptyError struct {
	Err error
}

func (e *JSONEmptyError) Error() string {
	return "body must not be empty"
}

func (e *JSONEmptyError) Unwrap() error {
	return e.Err
}

// JSONSyntaxError reports malformed JSON in the request body.
type JSONSyntaxError struct {
	// Offset is the 1-based byte offset of the error.
	Offset int64
	Err    error
}

func (e *JSONSyntaxError) Error() string {
	return fmt.Sprintf("body contains badly-formed JSON (at character %d)", e.Offset)
}

func (e *JSONSyntaxError) Unwrap() error {
	return e.Err
}

// JSONTypeError reports a JSON value that cannot be decoded into the target Go type.
type JSONTypeError struct {
	// Field is the JSON pointer to the value with the incorrect type.
	Field string
	// Offset is the 1-based byte offset of the value.
	Offset int64
	Err    error
}

func (e *JSONTypeError) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("body contains incorrect JSON type for field %q", e.Field)
	}

	return fmt.Sprintf("body contains incorrect JSON type (at character %d)", e.Offset)
}

func (e *JSONTypeError) Unwrap() error {
	return e.Err
}

// JSONTargetError reports that the decode target is not a non-nil pointer.
type JSONTargetError struct {
	Err error
}

func (e *JSONTargetError) Error() string {
	return fmt.Sprintf("invalid unmarshal error: %v", e.Err)
}

func (e *JSONTargetError) Unwrap() error {
	return e.Err
}

// JSONMultipleValuesError reports more than one JSON value in the request body.
type JSONMultipleValuesError struct {
	Err error
}

func (e *JSONMultipleValuesError) Error() string {
	return "body must only contain a single JSON value"
}

func (e *JSONMultipleValuesError) Unwrap() error {
	return e.Err
}

var (
	_ JSONError = (*JSONEmptyError)(nil)
	_ JSONError = (*JSONSyntaxError)(nil)
	_ JSONError = (*JSONTypeError)(nil)
	_ JSONError = (*JSONTargetError)(nil)
	_ JSONError = (*JSONMultipleValuesError)(nil)
)

func DecodeJSON[T any](r *http.Request, dst T) error {
	dec := jsontext.NewDecoder(r.Body)
	defer r.Body.Close()

	err := json.UnmarshalDecode(dec, dst)
	if err != nil {
		if errors.Is(err, io.EOF) {
			return &JSONEmptyError{Err: err}
		}

		if syntacticError, ok := errors.AsType[*jsontext.SyntacticError](err); ok {
			return &JSONSyntaxError{
				Offset: syntacticError.ByteOffset + 1,
				Err:    err,
			}
		}

		if semanticError, ok := errors.AsType[*json.SemanticError](err); ok {
			if semanticError.JSONKind == jsontext.KindInvalid {
				return &JSONTargetError{Err: err}
			}

			return &JSONTypeError{
				Field:  string(semanticError.JSONPointer),
				Offset: semanticError.ByteOffset + 1,
				Err:    err,
			}
		}

		return err
	}

	if err := json.UnmarshalDecode(dec, &struct{}{}); !errors.Is(err, io.EOF) {
		return &JSONMultipleValuesError{Err: err}
	}

	return nil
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

func SetRespHeaderInt32(w http.ResponseWriter, name string, value int32) {
	SetRespHeader(w, name, strconv.FormatInt(int64(value), 10))
}

func SetRespHeaderInt64(w http.ResponseWriter, name string, value int64) {
	SetRespHeader(w, name, strconv.FormatInt(value, 10))
}

func SetRespHeaderUint(w http.ResponseWriter, name string, value uint) {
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

func SetReqHeaderInt32(r *http.Request, name string, value int32) {
	SetReqHeader(r, name, strconv.FormatInt(int64(value), 10))
}

func SetReqHeaderInt64(r *http.Request, name string, value int64) {
	SetReqHeader(r, name, strconv.FormatInt(value, 10))
}

func SetReqHeaderUint(r *http.Request, name string, value uint) {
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
