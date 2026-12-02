package reflectx

import (
	"encoding"
	"errors"
	"fmt"
	"net/url"
	"reflect"
	"strconv"
	"time"
	"unsafe"
)

// SetValueString parses raw into v. It supports encoding.TextUnmarshaler,
// time.Duration, time.Location, url.URL, pointers and the primitive kinds.
// v must be settable.
func SetValueString(v reflect.Value, raw string) error {
	if !v.IsValid() {
		return errors.New("reflectx: set invalid value")
	}

	if !v.CanSet() {
		return fmt.Errorf("reflectx: %s is not settable", v.Type())
	}

	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			v.Set(reflect.New(v.Type().Elem()))
		}

		return SetValueString(v.Elem(), raw)
	}

	if v.Kind() == reflect.Interface {
		if v.IsNil() {
			return fmt.Errorf("reflectx: cannot set nil %s", v.Type())
		}

		elem := reflect.New(v.Elem().Type()).Elem()
		if err := SetValueString(elem, raw); err != nil {
			return err
		}

		v.Set(elem)

		return nil
	}

	if u, ok := asTextUnmarshaler(v); ok {
		if err := u.UnmarshalText([]byte(raw)); err != nil {
			return fmt.Errorf("reflectx: set %s from %q: %w", v.Type(), raw, err)
		}

		return nil
	}

	switch v.Type() {
	case reflect.TypeFor[time.Duration]():
		d, err := time.ParseDuration(raw)
		if err != nil {
			return fmt.Errorf("reflectx: set %s from %q: %w", v.Type(), raw, err)
		}

		v.SetInt(int64(d))

		return nil
	case reflect.TypeFor[time.Location]():
		loc, err := time.LoadLocation(raw)
		if err != nil {
			return fmt.Errorf("reflectx: set %s from %q: %w", v.Type(), raw, err)
		}

		v.Set(reflect.ValueOf(*loc))

		return nil
	case reflect.TypeFor[url.URL]():
		u, err := url.Parse(raw)
		if err != nil {
			return fmt.Errorf("reflectx: set %s from %q: %w", v.Type(), raw, err)
		}

		v.Set(reflect.ValueOf(*u))

		return nil
	}

	var err error

	switch v.Kind() {
	case reflect.String:
		v.SetString(raw)
		return nil
	case reflect.Bool:
		var b bool
		b, err = strconv.ParseBool(raw)
		if err == nil {
			v.SetBool(b)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		var n int64
		n, err = strconv.ParseInt(raw, 10, v.Type().Bits())
		if err == nil {
			v.SetInt(n)
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		var n uint64
		n, err = strconv.ParseUint(raw, 10, v.Type().Bits())
		if err == nil {
			v.SetUint(n)
		}
	case reflect.Float32, reflect.Float64:
		var f float64
		f, err = strconv.ParseFloat(raw, v.Type().Bits())
		if err == nil {
			v.SetFloat(f)
		}
	case reflect.Complex64, reflect.Complex128:
		var c complex128
		c, err = strconv.ParseComplex(raw, v.Type().Bits())
		if err == nil {
			v.SetComplex(c)
		}
	default:
		return fmt.Errorf("reflectx: unsupported type %s", v.Type())
	}

	if err != nil {
		return fmt.Errorf("reflectx: set %s from %q: %w", v.Type(), raw, err)
	}

	return nil
}

// SetValue sets v to raw. String raw values are parsed by SetValueString.
// Otherwise it follows and allocates pointers, supports interfaces, and sets
// or converts raw when possible. v must be settable.
func SetValue[T any](v reflect.Value, raw T) error {
	if !v.IsValid() {
		return errors.New("reflectx: set invalid value")
	}

	if !v.CanSet() {
		return fmt.Errorf("reflectx: %s is not settable", v.Type())
	}

	rv := reflect.ValueOf(raw)
	if !rv.IsValid() {
		switch v.Kind() {
		case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice, reflect.UnsafePointer:
			v.SetZero()
			return nil
		default:
			return fmt.Errorf("reflectx: cannot set %s from nil", v.Type())
		}
	}

	if IsByteSlices(v) {
		target, ok := IndirectValueAlloc(v)
		if !ok {
			return fmt.Errorf("reflectx: cannot set %s from []byte", v.Type())
		}

		if rv.Kind() == reflect.String {
			s := rv.String()
			b := unsafe.Slice(unsafe.StringData(s), len(s))
			target.SetBytes(b)
			return nil
		}

		target.SetBytes(rv.Bytes())
		return nil
	}

	if rv.Kind() == reflect.String {
		return SetValueString(v, rv.String())
	}

	if v.Kind() == reflect.Interface {
		if rv.Type().AssignableTo(v.Type()) {
			v.Set(rv)
			return nil
		}

		if v.IsNil() {
			return fmt.Errorf("reflectx: cannot set nil %s", v.Type())
		}

		elem := reflect.New(v.Elem().Type()).Elem()
		if err := SetValue(elem, raw); err != nil {
			return err
		}

		v.Set(elem)
		return nil
	}

	if v.Kind() == reflect.Pointer {
		if rv.Type().AssignableTo(v.Type()) {
			v.Set(rv)
			return nil
		}

		if v.IsNil() {
			v.Set(reflect.New(v.Type().Elem()))
		}

		return SetValue(v.Elem(), raw)
	}

	if rv.Type().AssignableTo(v.Type()) {
		v.Set(rv)
		return nil
	}

	sameKind := rv.Kind() == v.Kind()
	numeric := isNumeric(rv.Kind()) && isNumeric(v.Kind())
	convertible := rv.Type().ConvertibleTo(v.Type())

	if convertible && (sameKind || numeric) {
		v.Set(rv.Convert(v.Type()))
		return nil
	}

	return fmt.Errorf("reflectx: cannot set %s from %s", v.Type(), rv.Type())
}

func isNumeric(k reflect.Kind) bool {
	switch k {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64,
		reflect.Complex64, reflect.Complex128:
		return true
	}

	return false
}

func asTextUnmarshaler(v reflect.Value) (encoding.TextUnmarshaler, bool) {
	if v.CanInterface() {
		if u, ok := v.Interface().(encoding.TextUnmarshaler); ok {
			return u, true
		}
	}

	if v.CanAddr() && v.Addr().CanInterface() {
		if u, ok := v.Addr().Interface().(encoding.TextUnmarshaler); ok {
			return u, true
		}
	}

	return nil, false
}
