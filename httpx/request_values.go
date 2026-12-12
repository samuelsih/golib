package httpx

import (
	"errors"
	"fmt"
	"net/http"
	"net/textproto"
	"strconv"
	"time"
	"uuid"

	"github.com/guregu/null/v6"
)

// Targets identify where a value was read from.
const (
	TargetPath           = "path"
	TargetQuery          = "query"
	TargetForm           = "form"
	TargetCookie         = "cookie"
	TargetRequestHeader  = "request header"
	TargetResponseHeader = "response header"
)

// ValueParseError reports a value that cannot be parsed from a path, query,
// form, cookie, request header, or response header.
type ValueParseError struct {
	// Target identifies the source, such as "query" or "request header".
	Target string

	// Name is the value name.
	Name string

	// ActualErr is the underlying parse error.
	ActualErr error
}

func (e ValueParseError) Error() string {
	return fmt.Sprintf("parse %s %q: %v", e.Target, e.Name, e.ActualErr)
}

func (e ValueParseError) Unwrap() error {
	return e.ActualErr
}

func PathValue(r *http.Request, name string) string {
	return r.PathValue(name)
}

func PathValueBool(r *http.Request, name string) (bool, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return false, nil
	}

	v, err := strconv.ParseBool(raw)
	if err != nil {
		return false, ValueParseError{Target: TargetPath, Name: name, ActualErr: err}
	}

	return v, nil
}

func PathValueInt(r *http.Request, name string) (int, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, ValueParseError{Target: TargetPath, Name: name, ActualErr: err}
	}

	return v, nil
}

func PathValueInt8(r *http.Request, name string) (int8, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 8)
	if err != nil {
		return 0, ValueParseError{Target: TargetPath, Name: name, ActualErr: err}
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
		return 0, ValueParseError{Target: TargetPath, Name: name, ActualErr: err}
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
		return 0, ValueParseError{Target: TargetPath, Name: name, ActualErr: err}
	}

	return int32(v), nil
}

func PathValueInt64(r *http.Request, name string) (int64, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, ValueParseError{Target: TargetPath, Name: name, ActualErr: err}
	}

	return v, nil
}

func PathValueTime(r *http.Request, name, format string) (time.Time, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return time.Time{}, nil
	}

	v, err := time.Parse(format, raw)
	if err != nil {
		return time.Time{}, ValueParseError{Target: TargetPath, Name: name, ActualErr: err}
	}

	return v, nil
}

func PathValueUint(r *http.Request, name string) (uint, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, strconv.IntSize)
	if err != nil {
		return 0, ValueParseError{Target: TargetPath, Name: name, ActualErr: err}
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
		return 0, ValueParseError{Target: TargetPath, Name: name, ActualErr: err}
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
		return 0, ValueParseError{Target: TargetPath, Name: name, ActualErr: err}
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
		return 0, ValueParseError{Target: TargetPath, Name: name, ActualErr: err}
	}

	return float32(v), nil
}

func PathValueFloat64(r *http.Request, name string) (float64, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, ValueParseError{Target: TargetPath, Name: name, ActualErr: err}
	}

	return v, nil
}

func PathValueUint32(r *http.Request, name string) (uint32, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		return 0, ValueParseError{Target: TargetPath, Name: name, ActualErr: err}
	}

	return uint32(v), nil
}

func PathValueUint64(r *http.Request, name string) (uint64, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, ValueParseError{Target: TargetPath, Name: name, ActualErr: err}
	}

	return v, nil
}

func PathValueUUID(r *http.Request, name string) (uuid.UUID, error) {
	raw := r.PathValue(name)
	if raw == "" {
		return uuid.Nil(), nil
	}

	v, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil(), ValueParseError{Target: TargetPath, Name: name, ActualErr: err}
	}

	return v, nil
}

func QueryParam(r *http.Request, name string) string {
	return r.URL.Query().Get(name)
}

func QueryParamNullString(r *http.Request, name string) (null.String, error) {
	values := r.URL.Query()
	if !values.Has(name) {
		return null.String{}, nil
	}

	return null.StringFrom(values.Get(name)), nil
}

func QueryParamBool(r *http.Request, name string) (bool, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return false, nil
	}

	v, err := strconv.ParseBool(raw)
	if err != nil {
		return false, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return v, nil
}

func QueryParamNullBool(r *http.Request, name string) (null.Bool, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return null.Bool{}, nil
	}

	parsed, err := strconv.ParseBool(raw)
	if err != nil {
		return null.Bool{}, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return null.BoolFrom(parsed), nil
}

func QueryParamInt(r *http.Request, name string) (int, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return v, nil
}

func QueryParamNullInt(r *http.Request, name string) (null.Int, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return null.Int{}, nil
	}

	v, err := strconv.Atoi(raw)
	if err != nil {
		return null.Int{}, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return null.IntFrom(int64(v)), nil
}

func QueryParamInt8(r *http.Request, name string) (int8, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 8)
	if err != nil {
		return 0, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return int8(v), nil
}

func QueryParamNullInt8(r *http.Request, name string) (null.Value[int8], error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return null.Value[int8]{}, nil
	}

	v, err := strconv.ParseInt(raw, 10, 8)
	if err != nil {
		return null.Value[int8]{}, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return null.ValueFrom(int8(v)), nil
}

func QueryParamInt16(r *http.Request, name string) (int16, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 16)
	if err != nil {
		return 0, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return int16(v), nil
}

func QueryParamNullInt16(r *http.Request, name string) (null.Int16, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return null.Int16{}, nil
	}

	v, err := strconv.ParseInt(raw, 10, 16)
	if err != nil {
		return null.Int16{}, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return null.Int16From(int16(v)), nil
}

func QueryParamInt32(r *http.Request, name string) (int32, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return 0, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return int32(v), nil
}

func QueryParamNullInt32(r *http.Request, name string) (null.Int32, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return null.Int32{}, nil
	}

	v, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return null.Int32{}, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return null.Int32From(int32(v)), nil
}

func QueryParamInt64(r *http.Request, name string) (int64, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return v, nil
}

func QueryParamNullInt64(r *http.Request, name string) (null.Int64, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return null.Int64{}, nil
	}

	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return null.Int64{}, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return null.IntFrom(v), nil
}

func QueryParamUint(r *http.Request, name string) (uint, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, strconv.IntSize)
	if err != nil {
		return 0, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return uint(v), nil
}

func QueryParamNullUint(r *http.Request, name string) (null.Value[uint], error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return null.Value[uint]{}, nil
	}

	v, err := strconv.ParseUint(raw, 10, strconv.IntSize)
	if err != nil {
		return null.Value[uint]{}, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return null.ValueFrom(uint(v)), nil
}

func QueryParamUint8(r *http.Request, name string) (uint8, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 8)
	if err != nil {
		return 0, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return uint8(v), nil
}

func QueryParamNullUint8(r *http.Request, name string) (null.Value[uint8], error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return null.Value[uint8]{}, nil
	}

	v, err := strconv.ParseUint(raw, 10, 8)
	if err != nil {
		return null.Value[uint8]{}, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return null.ValueFrom(uint8(v)), nil
}

func QueryParamUint16(r *http.Request, name string) (uint16, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 16)
	if err != nil {
		return 0, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return uint16(v), nil
}

func QueryParamNullUint16(r *http.Request, name string) (null.Value[uint16], error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return null.Value[uint16]{}, nil
	}

	v, err := strconv.ParseUint(raw, 10, 16)
	if err != nil {
		return null.Value[uint16]{}, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return null.ValueFrom(uint16(v)), nil
}

func QueryParamFloat32(r *http.Request, name string) (float32, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseFloat(raw, 32)
	if err != nil {
		return 0, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return float32(v), nil
}

func QueryParamNullFloat32(r *http.Request, name string) (null.Value[float32], error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return null.Value[float32]{}, nil
	}

	v, err := strconv.ParseFloat(raw, 32)
	if err != nil {
		return null.Value[float32]{}, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return null.ValueFrom(float32(v)), nil
}

func QueryParamFloat64(r *http.Request, name string) (float64, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return v, nil
}

func QueryParamNullFloat64(r *http.Request, name string) (null.Float, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return null.Float{}, nil
	}

	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return null.Float{}, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return null.FloatFrom(v), nil
}

func QueryParamUint32(r *http.Request, name string) (uint32, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		return 0, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return uint32(v), nil
}

func QueryParamNullUint32(r *http.Request, name string) (null.Value[uint32], error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return null.Value[uint32]{}, nil
	}

	v, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		return null.Value[uint32]{}, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return null.ValueFrom(uint32(v)), nil
}

func QueryParamUint64(r *http.Request, name string) (uint64, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return v, nil
}

func QueryParamNullUint64(r *http.Request, name string) (null.Value[uint64], error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return null.Value[uint64]{}, nil
	}

	v, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return null.Value[uint64]{}, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return null.ValueFrom(v), nil
}

func QueryParamUUID(r *http.Request, name string) (uuid.UUID, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return uuid.Nil(), nil
	}

	v, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil(), ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return v, nil
}

func QueryParamNullUUID(r *http.Request, name string) (null.Value[uuid.UUID], error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return null.Value[uuid.UUID]{}, nil
	}

	v, err := uuid.Parse(raw)
	if err != nil {
		return null.Value[uuid.UUID]{}, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return null.ValueFrom(v), nil
}

func QueryParamTime(r *http.Request, name, format string) (time.Time, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return time.Time{}, nil
	}

	v, err := time.Parse(format, raw)
	if err != nil {
		return time.Time{}, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return v, nil
}

func QueryParamNullTime(r *http.Request, name, format string) (null.Time, error) {
	raw := QueryParam(r, name)
	if raw == "" {
		return null.Time{}, nil
	}

	v, err := time.Parse(format, raw)
	if err != nil {
		return null.Time{}, ValueParseError{Target: TargetQuery, Name: name, ActualErr: err}
	}

	return null.TimeFrom(v), nil
}

func FormValue(r *http.Request, name string) string {
	v := r.FormValue(name)
	if v == "" {
		v = r.PostFormValue(name)
	}

	return v
}

func FormValueNullString(r *http.Request, name string) (null.String, error) {
	if r.Form == nil {
		_ = r.ParseMultipartForm(32 << 20) // defaultMaxMem from stdlib
	}

	if !r.Form.Has(name) {
		return null.String{}, nil
	}

	return null.StringFrom(FormValue(r, name)), nil
}

func FormValueBool(r *http.Request, name string) (bool, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return false, nil
	}

	v, err := strconv.ParseBool(raw)
	if err != nil {
		return false, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return v, nil
}

func FormValueNullBool(r *http.Request, name string) (null.Bool, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return null.Bool{}, nil
	}

	parsed, err := strconv.ParseBool(raw)
	if err != nil {
		return null.Bool{}, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return null.BoolFrom(parsed), nil
}

func FormValueInt(r *http.Request, name string) (int, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return v, nil
}

func FormValueNullInt(r *http.Request, name string) (null.Int, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return null.Int{}, nil
	}

	v, err := strconv.Atoi(raw)
	if err != nil {
		return null.Int{}, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return null.IntFrom(int64(v)), nil
}

func FormValueInt8(r *http.Request, name string) (int8, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 8)
	if err != nil {
		return 0, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return int8(v), nil
}

func FormValueNullInt8(r *http.Request, name string) (null.Value[int8], error) {
	raw := FormValue(r, name)
	if raw == "" {
		return null.Value[int8]{}, nil
	}

	v, err := strconv.ParseInt(raw, 10, 8)
	if err != nil {
		return null.Value[int8]{}, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return null.ValueFrom(int8(v)), nil
}

func FormValueInt16(r *http.Request, name string) (int16, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 16)
	if err != nil {
		return 0, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return int16(v), nil
}

func FormValueNullInt16(r *http.Request, name string) (null.Int16, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return null.Int16{}, nil
	}

	v, err := strconv.ParseInt(raw, 10, 16)
	if err != nil {
		return null.Int16{}, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return null.Int16From(int16(v)), nil
}

func FormValueInt32(r *http.Request, name string) (int32, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return 0, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return int32(v), nil
}

func FormValueNullInt32(r *http.Request, name string) (null.Int32, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return null.Int32{}, nil
	}

	v, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return null.Int32{}, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return null.Int32From(int32(v)), nil
}

func FormValueInt64(r *http.Request, name string) (int64, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return v, nil
}

func FormValueNullInt64(r *http.Request, name string) (null.Int64, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return null.Int64{}, nil
	}

	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return null.Int64{}, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return null.IntFrom(v), nil
}

func FormValueUint(r *http.Request, name string) (uint, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, strconv.IntSize)
	if err != nil {
		return 0, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return uint(v), nil
}

func FormValueNullUint(r *http.Request, name string) (null.Value[uint], error) {
	raw := FormValue(r, name)
	if raw == "" {
		return null.Value[uint]{}, nil
	}

	v, err := strconv.ParseUint(raw, 10, strconv.IntSize)
	if err != nil {
		return null.Value[uint]{}, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return null.ValueFrom(uint(v)), nil
}

func FormValueUint8(r *http.Request, name string) (uint8, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 8)
	if err != nil {
		return 0, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return uint8(v), nil
}

func FormValueNullUint8(r *http.Request, name string) (null.Value[uint8], error) {
	raw := FormValue(r, name)
	if raw == "" {
		return null.Value[uint8]{}, nil
	}

	v, err := strconv.ParseUint(raw, 10, 8)
	if err != nil {
		return null.Value[uint8]{}, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return null.ValueFrom(uint8(v)), nil
}

func FormValueUint16(r *http.Request, name string) (uint16, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 16)
	if err != nil {
		return 0, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return uint16(v), nil
}

func FormValueNullUint16(r *http.Request, name string) (null.Value[uint16], error) {
	raw := FormValue(r, name)
	if raw == "" {
		return null.Value[uint16]{}, nil
	}

	v, err := strconv.ParseUint(raw, 10, 16)
	if err != nil {
		return null.Value[uint16]{}, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return null.ValueFrom(uint16(v)), nil
}

func FormValueFloat32(r *http.Request, name string) (float32, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseFloat(raw, 32)
	if err != nil {
		return 0, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return float32(v), nil
}

func FormValueNullFloat32(r *http.Request, name string) (null.Value[float32], error) {
	raw := FormValue(r, name)
	if raw == "" {
		return null.Value[float32]{}, nil
	}

	v, err := strconv.ParseFloat(raw, 32)
	if err != nil {
		return null.Value[float32]{}, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return null.ValueFrom(float32(v)), nil
}

func FormValueFloat64(r *http.Request, name string) (float64, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return v, nil
}

func FormValueNullFloat64(r *http.Request, name string) (null.Float, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return null.Float{}, nil
	}

	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return null.Float{}, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return null.FloatFrom(v), nil
}

func FormValueUint32(r *http.Request, name string) (uint32, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		return 0, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return uint32(v), nil
}

func FormValueNullUint32(r *http.Request, name string) (null.Value[uint32], error) {
	raw := FormValue(r, name)
	if raw == "" {
		return null.Value[uint32]{}, nil
	}

	v, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		return null.Value[uint32]{}, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return null.ValueFrom(uint32(v)), nil
}

func FormValueUint64(r *http.Request, name string) (uint64, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return v, nil
}

func FormValueNullUint64(r *http.Request, name string) (null.Value[uint64], error) {
	raw := FormValue(r, name)
	if raw == "" {
		return null.Value[uint64]{}, nil
	}

	v, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return null.Value[uint64]{}, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return null.ValueFrom(v), nil
}

func FormValueUUID(r *http.Request, name string) (uuid.UUID, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return uuid.Nil(), nil
	}

	v, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil(), ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return v, nil
}

func FormValueNullUUID(r *http.Request, name string) (null.Value[uuid.UUID], error) {
	raw := FormValue(r, name)
	if raw == "" {
		return null.Value[uuid.UUID]{}, nil
	}

	v, err := uuid.Parse(raw)
	if err != nil {
		return null.Value[uuid.UUID]{}, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return null.ValueFrom(v), nil
}

func FormValueTime(r *http.Request, name, format string) (time.Time, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return time.Time{}, nil
	}

	v, err := time.Parse(format, raw)
	if err != nil {
		return time.Time{}, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return v, nil
}

func FormValueNullTime(r *http.Request, name, format string) (null.Time, error) {
	raw := FormValue(r, name)
	if raw == "" {
		return null.Time{}, nil
	}

	v, err := time.Parse(format, raw)
	if err != nil {
		return null.Time{}, ValueParseError{Target: TargetForm, Name: name, ActualErr: err}
	}

	return null.TimeFrom(v), nil
}

func Cookie(r *http.Request, name string) string {
	c, err := r.Cookie(name)
	if err != nil {
		return ""
	}

	return c.Value
}

func CookieNullString(r *http.Request, name string) (null.String, error) {
	c, err := r.Cookie(name)
	if errors.Is(err, http.ErrNoCookie) {
		return null.String{}, nil
	}

	if err != nil {
		return null.String{}, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return null.StringFrom(c.Value), nil
}

func CookieBool(r *http.Request, name string) (bool, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return false, nil
	}

	v, err := strconv.ParseBool(raw)
	if err != nil {
		return false, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return v, nil
}

func CookieNullBool(r *http.Request, name string) (null.Bool, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return null.Bool{}, nil
	}

	parsed, err := strconv.ParseBool(raw)
	if err != nil {
		return null.Bool{}, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return null.BoolFrom(parsed), nil
}

func CookieInt(r *http.Request, name string) (int, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return v, nil
}

func CookieNullInt(r *http.Request, name string) (null.Int, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return null.Int{}, nil
	}

	v, err := strconv.Atoi(raw)
	if err != nil {
		return null.Int{}, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return null.IntFrom(int64(v)), nil
}

func CookieInt8(r *http.Request, name string) (int8, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 8)
	if err != nil {
		return 0, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return int8(v), nil
}

func CookieNullInt8(r *http.Request, name string) (null.Value[int8], error) {
	raw := Cookie(r, name)
	if raw == "" {
		return null.Value[int8]{}, nil
	}

	v, err := strconv.ParseInt(raw, 10, 8)
	if err != nil {
		return null.Value[int8]{}, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return null.ValueFrom(int8(v)), nil
}

func CookieInt16(r *http.Request, name string) (int16, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 16)
	if err != nil {
		return 0, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return int16(v), nil
}

func CookieNullInt16(r *http.Request, name string) (null.Int16, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return null.Int16{}, nil
	}

	v, err := strconv.ParseInt(raw, 10, 16)
	if err != nil {
		return null.Int16{}, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return null.Int16From(int16(v)), nil
}

func CookieInt32(r *http.Request, name string) (int32, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return 0, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return int32(v), nil
}

func CookieNullInt32(r *http.Request, name string) (null.Int32, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return null.Int32{}, nil
	}

	v, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return null.Int32{}, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return null.Int32From(int32(v)), nil
}

func CookieInt64(r *http.Request, name string) (int64, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return v, nil
}

func CookieNullInt64(r *http.Request, name string) (null.Int64, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return null.Int64{}, nil
	}

	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return null.Int64{}, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return null.IntFrom(v), nil
}

func CookieUint(r *http.Request, name string) (uint, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, strconv.IntSize)
	if err != nil {
		return 0, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return uint(v), nil
}

func CookieNullUint(r *http.Request, name string) (null.Value[uint], error) {
	raw := Cookie(r, name)
	if raw == "" {
		return null.Value[uint]{}, nil
	}

	v, err := strconv.ParseUint(raw, 10, strconv.IntSize)
	if err != nil {
		return null.Value[uint]{}, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return null.ValueFrom(uint(v)), nil
}

func CookieUint8(r *http.Request, name string) (uint8, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 8)
	if err != nil {
		return 0, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return uint8(v), nil
}

func CookieNullUint8(r *http.Request, name string) (null.Value[uint8], error) {
	raw := Cookie(r, name)
	if raw == "" {
		return null.Value[uint8]{}, nil
	}

	v, err := strconv.ParseUint(raw, 10, 8)
	if err != nil {
		return null.Value[uint8]{}, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return null.ValueFrom(uint8(v)), nil
}

func CookieUint16(r *http.Request, name string) (uint16, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 16)
	if err != nil {
		return 0, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return uint16(v), nil
}

func CookieNullUint16(r *http.Request, name string) (null.Value[uint16], error) {
	raw := Cookie(r, name)
	if raw == "" {
		return null.Value[uint16]{}, nil
	}

	v, err := strconv.ParseUint(raw, 10, 16)
	if err != nil {
		return null.Value[uint16]{}, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return null.ValueFrom(uint16(v)), nil
}

func CookieFloat32(r *http.Request, name string) (float32, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseFloat(raw, 32)
	if err != nil {
		return 0, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return float32(v), nil
}

func CookieNullFloat32(r *http.Request, name string) (null.Value[float32], error) {
	raw := Cookie(r, name)
	if raw == "" {
		return null.Value[float32]{}, nil
	}

	v, err := strconv.ParseFloat(raw, 32)
	if err != nil {
		return null.Value[float32]{}, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return null.ValueFrom(float32(v)), nil
}

func CookieFloat64(r *http.Request, name string) (float64, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return v, nil
}

func CookieNullFloat64(r *http.Request, name string) (null.Float, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return null.Float{}, nil
	}

	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return null.Float{}, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return null.FloatFrom(v), nil
}

func CookieUint32(r *http.Request, name string) (uint32, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		return 0, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return uint32(v), nil
}

func CookieNullUint32(r *http.Request, name string) (null.Value[uint32], error) {
	raw := Cookie(r, name)
	if raw == "" {
		return null.Value[uint32]{}, nil
	}

	v, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		return null.Value[uint32]{}, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return null.ValueFrom(uint32(v)), nil
}

func CookieUint64(r *http.Request, name string) (uint64, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return v, nil
}

func CookieNullUint64(r *http.Request, name string) (null.Value[uint64], error) {
	raw := Cookie(r, name)
	if raw == "" {
		return null.Value[uint64]{}, nil
	}

	v, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return null.Value[uint64]{}, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return null.ValueFrom(v), nil
}

func CookieUUID(r *http.Request, name string) (uuid.UUID, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return uuid.Nil(), nil
	}

	v, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil(), ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return v, nil
}

func CookieNullUUID(r *http.Request, name string) (null.Value[uuid.UUID], error) {
	raw := Cookie(r, name)
	if raw == "" {
		return null.Value[uuid.UUID]{}, nil
	}

	v, err := uuid.Parse(raw)
	if err != nil {
		return null.Value[uuid.UUID]{}, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return null.ValueFrom(v), nil
}

func CookieTime(r *http.Request, name, format string) (time.Time, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return time.Time{}, nil
	}

	v, err := time.Parse(format, raw)
	if err != nil {
		return time.Time{}, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return v, nil
}

func CookieNullTime(r *http.Request, name, format string) (null.Time, error) {
	raw := Cookie(r, name)
	if raw == "" {
		return null.Time{}, nil
	}

	v, err := time.Parse(format, raw)
	if err != nil {
		return null.Time{}, ValueParseError{Target: TargetCookie, Name: name, ActualErr: err}
	}

	return null.TimeFrom(v), nil
}

func GetRespHeader(w http.ResponseWriter, name string) string {
	return w.Header().Get(name)
}

func GetRespHeaderBool(w http.ResponseWriter, name string) (bool, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return false, nil
	}

	v, err := strconv.ParseBool(raw)
	if err != nil {
		return false, ValueParseError{Target: TargetResponseHeader, Name: name, ActualErr: err}
	}

	return v, nil
}

func GetRespHeaderInt(w http.ResponseWriter, name string) (int, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, ValueParseError{Target: TargetResponseHeader, Name: name, ActualErr: err}
	}

	return v, nil
}

func GetRespHeaderInt8(w http.ResponseWriter, name string) (int8, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 8)
	if err != nil {
		return 0, ValueParseError{Target: TargetResponseHeader, Name: name, ActualErr: err}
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
		return 0, ValueParseError{Target: TargetResponseHeader, Name: name, ActualErr: err}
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
		return 0, ValueParseError{Target: TargetResponseHeader, Name: name, ActualErr: err}
	}

	return int32(v), nil
}

func GetRespHeaderInt64(w http.ResponseWriter, name string) (int64, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, ValueParseError{Target: TargetResponseHeader, Name: name, ActualErr: err}
	}

	return v, nil
}

func GetRespHeaderUint(w http.ResponseWriter, name string) (uint, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, strconv.IntSize)
	if err != nil {
		return 0, ValueParseError{Target: TargetResponseHeader, Name: name, ActualErr: err}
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
		return 0, ValueParseError{Target: TargetResponseHeader, Name: name, ActualErr: err}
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
		return 0, ValueParseError{Target: TargetResponseHeader, Name: name, ActualErr: err}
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
		return 0, ValueParseError{Target: TargetResponseHeader, Name: name, ActualErr: err}
	}

	return float32(v), nil
}

func GetRespHeaderFloat64(w http.ResponseWriter, name string) (float64, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, ValueParseError{Target: TargetResponseHeader, Name: name, ActualErr: err}
	}

	return v, nil
}

func GetRespHeaderUint32(w http.ResponseWriter, name string) (uint32, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		return 0, ValueParseError{Target: TargetResponseHeader, Name: name, ActualErr: err}
	}

	return uint32(v), nil
}

func GetRespHeaderUint64(w http.ResponseWriter, name string) (uint64, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, ValueParseError{Target: TargetResponseHeader, Name: name, ActualErr: err}
	}

	return v, nil
}

func GetRespHeaderUUID(w http.ResponseWriter, name string) (uuid.UUID, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return uuid.Nil(), nil
	}

	v, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil(), ValueParseError{Target: TargetResponseHeader, Name: name, ActualErr: err}
	}

	return v, nil
}

func GetRespHeaderTime(w http.ResponseWriter, name, format string) (time.Time, error) {
	raw := GetRespHeader(w, name)
	if raw == "" {
		return time.Time{}, nil
	}

	v, err := time.Parse(format, raw)
	if err != nil {
		return time.Time{}, ValueParseError{Target: TargetResponseHeader, Name: name, ActualErr: err}
	}

	return v, nil
}

func SetRespHeader(w http.ResponseWriter, name, value string) {
	setHeader(w.Header(), name, value)
}

func SetRespHeaderNullString(w http.ResponseWriter, name string, value null.String) {
	if !value.Valid {
		return
	}

	SetRespHeader(w, name, value.ValueOrZero())
}

func SetRespHeaderBool(w http.ResponseWriter, name string, value bool) {
	SetRespHeader(w, name, strconv.FormatBool(value))
}

func SetRespHeaderNullBool(w http.ResponseWriter, name string, value null.Bool) {
	if !value.Valid {
		return
	}

	SetRespHeaderBool(w, name, value.ValueOrZero())
}

func SetRespHeaderInt(w http.ResponseWriter, name string, value int) {
	SetRespHeader(w, name, strconv.Itoa(value))
}

func SetRespHeaderNullInt(w http.ResponseWriter, name string, value null.Int) {
	if !value.Valid {
		return
	}

	SetRespHeaderInt64(w, name, value.ValueOrZero())
}

func SetRespHeaderInt8(w http.ResponseWriter, name string, value int8) {
	SetRespHeader(w, name, strconv.FormatInt(int64(value), 10))
}

func SetRespHeaderNullInt8(w http.ResponseWriter, name string, value null.Value[int8]) {
	if !value.Valid {
		return
	}

	SetRespHeaderInt8(w, name, value.ValueOrZero())
}

func SetRespHeaderInt16(w http.ResponseWriter, name string, value int16) {
	SetRespHeader(w, name, strconv.FormatInt(int64(value), 10))
}

func SetRespHeaderNullInt16(w http.ResponseWriter, name string, value null.Int16) {
	if !value.Valid {
		return
	}

	SetRespHeaderInt16(w, name, value.ValueOrZero())
}

func SetRespHeaderInt32(w http.ResponseWriter, name string, value int32) {
	SetRespHeader(w, name, strconv.FormatInt(int64(value), 10))
}

func SetRespHeaderNullInt32(w http.ResponseWriter, name string, value null.Int32) {
	if !value.Valid {
		return
	}

	SetRespHeaderInt32(w, name, value.ValueOrZero())
}

func SetRespHeaderInt64(w http.ResponseWriter, name string, value int64) {
	SetRespHeader(w, name, strconv.FormatInt(value, 10))
}

func SetRespHeaderNullInt64(w http.ResponseWriter, name string, value null.Int64) {
	if !value.Valid {
		return
	}

	SetRespHeaderInt64(w, name, value.ValueOrZero())
}

func SetRespHeaderUint(w http.ResponseWriter, name string, value uint) {
	SetRespHeader(w, name, strconv.FormatUint(uint64(value), 10))
}

func SetRespHeaderNullUint(w http.ResponseWriter, name string, value null.Value[uint]) {
	if !value.Valid {
		return
	}

	SetRespHeaderUint(w, name, value.ValueOrZero())
}

func SetRespHeaderUint8(w http.ResponseWriter, name string, value uint8) {
	SetRespHeader(w, name, strconv.FormatUint(uint64(value), 10))
}

func SetRespHeaderNullUint8(w http.ResponseWriter, name string, value null.Value[uint8]) {
	if !value.Valid {
		return
	}

	SetRespHeaderUint8(w, name, value.ValueOrZero())
}

func SetRespHeaderUint16(w http.ResponseWriter, name string, value uint16) {
	SetRespHeader(w, name, strconv.FormatUint(uint64(value), 10))
}

func SetRespHeaderNullUint16(w http.ResponseWriter, name string, value null.Value[uint16]) {
	if !value.Valid {
		return
	}

	SetRespHeaderUint16(w, name, value.ValueOrZero())
}

func SetRespHeaderFloat32(w http.ResponseWriter, name string, value float32) {
	SetRespHeader(w, name, strconv.FormatFloat(float64(value), 'g', -1, 32))
}

func SetRespHeaderNullFloat32(w http.ResponseWriter, name string, value null.Value[float32]) {
	if !value.Valid {
		return
	}

	SetRespHeaderFloat32(w, name, value.ValueOrZero())
}

func SetRespHeaderFloat64(w http.ResponseWriter, name string, value float64) {
	SetRespHeader(w, name, strconv.FormatFloat(value, 'g', -1, 64))
}

func SetRespHeaderNullFloat64(w http.ResponseWriter, name string, value null.Float) {
	if !value.Valid {
		return
	}

	SetRespHeaderFloat64(w, name, value.ValueOrZero())
}

func SetRespHeaderUint32(w http.ResponseWriter, name string, value uint32) {
	SetRespHeader(w, name, strconv.FormatUint(uint64(value), 10))
}

func SetRespHeaderNullUint32(w http.ResponseWriter, name string, value null.Value[uint32]) {
	if !value.Valid {
		return
	}

	SetRespHeaderUint32(w, name, value.ValueOrZero())
}

func SetRespHeaderUint64(w http.ResponseWriter, name string, value uint64) {
	SetRespHeader(w, name, strconv.FormatUint(value, 10))
}

func SetRespHeaderNullUint64(w http.ResponseWriter, name string, value null.Value[uint64]) {
	if !value.Valid {
		return
	}

	SetRespHeaderUint64(w, name, value.ValueOrZero())
}

func SetRespHeaderTime(w http.ResponseWriter, name string, value time.Time, format string) {
	SetRespHeader(w, name, value.Format(format))
}

func SetRespHeaderNullTime(w http.ResponseWriter, name string, value null.Time, format string) {
	if !value.Valid {
		return
	}

	SetRespHeaderTime(w, name, value.ValueOrZero(), format)
}

func SetRespHeaderStringer(w http.ResponseWriter, name string, value fmt.Stringer) {
	SetRespHeader(w, name, value.String())
}

func SetRespHeaderUUID(w http.ResponseWriter, name string, value uuid.UUID) {
	SetRespHeader(w, name, value.String())
}

func SetRespHeaderNullUUID(w http.ResponseWriter, name string, value null.Value[uuid.UUID]) {
	if !value.Valid {
		return
	}

	SetRespHeaderUUID(w, name, value.ValueOrZero())
}

func GetReqHeader(r *http.Request, name string) string {
	return r.Header.Get(name)
}

func GetReqHeaderNullString(r *http.Request, name string) (null.String, error) {
	if _, ok := r.Header[textproto.CanonicalMIMEHeaderKey(name)]; !ok {
		return null.String{}, nil
	}

	return null.StringFrom(GetReqHeader(r, name)), nil
}

func GetReqHeaderBool(r *http.Request, name string) (bool, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return false, nil
	}

	v, err := strconv.ParseBool(raw)
	if err != nil {
		return false, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return v, nil
}

func GetReqHeaderNullBool(r *http.Request, name string) (null.Bool, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return null.Bool{}, nil
	}

	parsed, err := strconv.ParseBool(raw)
	if err != nil {
		return null.Bool{}, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return null.BoolFrom(parsed), nil
}

func GetReqHeaderInt(r *http.Request, name string) (int, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return v, nil
}

func GetReqHeaderNullInt(r *http.Request, name string) (null.Int, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return null.Int{}, nil
	}

	v, err := strconv.Atoi(raw)
	if err != nil {
		return null.Int{}, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return null.IntFrom(int64(v)), nil
}

func GetReqHeaderInt8(r *http.Request, name string) (int8, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 8)
	if err != nil {
		return 0, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return int8(v), nil
}

func GetReqHeaderNullInt8(r *http.Request, name string) (null.Value[int8], error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return null.Value[int8]{}, nil
	}

	v, err := strconv.ParseInt(raw, 10, 8)
	if err != nil {
		return null.Value[int8]{}, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return null.ValueFrom(int8(v)), nil
}

func GetReqHeaderInt16(r *http.Request, name string) (int16, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 16)
	if err != nil {
		return 0, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return int16(v), nil
}

func GetReqHeaderNullInt16(r *http.Request, name string) (null.Int16, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return null.Int16{}, nil
	}

	v, err := strconv.ParseInt(raw, 10, 16)
	if err != nil {
		return null.Int16{}, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return null.Int16From(int16(v)), nil
}

func GetReqHeaderInt32(r *http.Request, name string) (int32, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return 0, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return int32(v), nil
}

func GetReqHeaderNullInt32(r *http.Request, name string) (null.Int32, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return null.Int32{}, nil
	}

	v, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return null.Int32{}, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return null.Int32From(int32(v)), nil
}

func GetReqHeaderInt64(r *http.Request, name string) (int64, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return v, nil
}

func GetReqHeaderNullInt64(r *http.Request, name string) (null.Int64, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return null.Int64{}, nil
	}

	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return null.Int64{}, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return null.IntFrom(v), nil
}

func GetReqHeaderUint(r *http.Request, name string) (uint, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, strconv.IntSize)
	if err != nil {
		return 0, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return uint(v), nil
}

func GetReqHeaderNullUint(r *http.Request, name string) (null.Value[uint], error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return null.Value[uint]{}, nil
	}

	v, err := strconv.ParseUint(raw, 10, strconv.IntSize)
	if err != nil {
		return null.Value[uint]{}, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return null.ValueFrom(uint(v)), nil
}

func GetReqHeaderUint8(r *http.Request, name string) (uint8, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 8)
	if err != nil {
		return 0, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return uint8(v), nil
}

func GetReqHeaderNullUint8(r *http.Request, name string) (null.Value[uint8], error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return null.Value[uint8]{}, nil
	}

	v, err := strconv.ParseUint(raw, 10, 8)
	if err != nil {
		return null.Value[uint8]{}, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return null.ValueFrom(uint8(v)), nil
}

func GetReqHeaderUint16(r *http.Request, name string) (uint16, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 16)
	if err != nil {
		return 0, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return uint16(v), nil
}

func GetReqHeaderNullUint16(r *http.Request, name string) (null.Value[uint16], error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return null.Value[uint16]{}, nil
	}

	v, err := strconv.ParseUint(raw, 10, 16)
	if err != nil {
		return null.Value[uint16]{}, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return null.ValueFrom(uint16(v)), nil
}

func GetReqHeaderFloat32(r *http.Request, name string) (float32, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseFloat(raw, 32)
	if err != nil {
		return 0, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return float32(v), nil
}

func GetReqHeaderNullFloat32(r *http.Request, name string) (null.Value[float32], error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return null.Value[float32]{}, nil
	}

	v, err := strconv.ParseFloat(raw, 32)
	if err != nil {
		return null.Value[float32]{}, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return null.ValueFrom(float32(v)), nil
}

func GetReqHeaderFloat64(r *http.Request, name string) (float64, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return v, nil
}

func GetReqHeaderNullFloat64(r *http.Request, name string) (null.Float, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return null.Float{}, nil
	}

	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return null.Float{}, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return null.FloatFrom(v), nil
}

func GetReqHeaderUint32(r *http.Request, name string) (uint32, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		return 0, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return uint32(v), nil
}

func GetReqHeaderNullUint32(r *http.Request, name string) (null.Value[uint32], error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return null.Value[uint32]{}, nil
	}

	v, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		return null.Value[uint32]{}, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return null.ValueFrom(uint32(v)), nil
}

func GetReqHeaderUint64(r *http.Request, name string) (uint64, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return v, nil
}

func GetReqHeaderNullUint64(r *http.Request, name string) (null.Value[uint64], error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return null.Value[uint64]{}, nil
	}

	v, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return null.Value[uint64]{}, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return null.ValueFrom(v), nil
}

func GetReqHeaderUUID(r *http.Request, name string) (uuid.UUID, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return uuid.Nil(), nil
	}

	v, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil(), ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return v, nil
}

func GetReqHeaderNullUUID(r *http.Request, name string) (null.Value[uuid.UUID], error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return null.Value[uuid.UUID]{}, nil
	}

	v, err := uuid.Parse(raw)
	if err != nil {
		return null.Value[uuid.UUID]{}, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return null.ValueFrom(v), nil
}

func GetReqHeaderTime(r *http.Request, name, format string) (time.Time, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return time.Time{}, nil
	}

	v, err := time.Parse(format, raw)
	if err != nil {
		return time.Time{}, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return v, nil
}

func GetReqHeaderNullTime(r *http.Request, name, format string) (null.Time, error) {
	raw := GetReqHeader(r, name)
	if raw == "" {
		return null.Time{}, nil
	}

	v, err := time.Parse(format, raw)
	if err != nil {
		return null.Time{}, ValueParseError{Target: TargetRequestHeader, Name: name, ActualErr: err}
	}

	return null.TimeFrom(v), nil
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
