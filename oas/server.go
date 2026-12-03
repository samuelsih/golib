package oas

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"

	"github.com/guregu/null/v6"
	"github.com/samuelsih/golib/httpx"
	"github.com/samuelsih/golib/reflectx"
)

// Router registers handlers on an httpx router.
type Router struct {
	r    *httpx.ReterRouter
	oapi OpenAPI
}

// New creates a Router with the given OpenAPI info.
func New(info Info) *Router {
	return &Router{
		r:    httpx.NewReterRouter(),
		oapi: OpenAPI{Info: info},
	}
}

// Router returns the underlying httpx router.
func (r *Router) Router() *httpx.ReterRouter {
	return r.r
}

// Use appends middlewares to the underlying router.
func (r *Router) Use(middlewares ...httpx.ReterMiddleware) {
	r.r.Use(middlewares...)
}

// ServeHTTP delegates to the underlying router.
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.r.ServeHTTP(w, req)
}

// OpenAPI returns the OpenAPI document with all registered operations.
func (r *Router) OpenAPI() (OpenAPI, error) {
	doc := r.oapi
	doc.OpenAPI = "3.1.0"

	return doc, nil
}

// Get registers a documented GET route.
func (r *Router) Get[I any, O Responder](path string, fn func(Ctx[I]) (O, error), op Op) {
	r.r.Get(path, bindHandler(fn))
	r.setOperation(path, http.MethodGet, op)
}

// Post registers a documented POST route.
func (r *Router) Post[I any, O Responder](path string, fn func(Ctx[I]) (O, error), op Op) {
	r.r.Post(path, bindHandler(fn))
	r.setOperation(path, http.MethodPost, op)
}

// Put registers a documented PUT route.
func (r *Router) Put[I any, O Responder](path string, fn func(Ctx[I]) (O, error), op Op) {
	r.r.Put(path, bindHandler(fn))
	r.setOperation(path, http.MethodPut, op)
}

// Patch registers a documented PATCH route.
func (r *Router) Patch[I any, O Responder](path string, fn func(Ctx[I]) (O, error), op Op) {
	r.r.Patch(path, bindHandler(fn))
	r.setOperation(path, http.MethodPatch, op)
}

// Delete registers a documented DELETE route.
func (r *Router) Delete[I any, O Responder](path string, fn func(Ctx[I]) (O, error), op Op) {
	r.r.Delete(path, bindHandler(fn))
	r.setOperation(path, http.MethodDelete, op)
}

// Head registers a documented HEAD route.
func (r *Router) Head[I any, O Responder](path string, fn func(Ctx[I]) (O, error), op Op) {
	r.r.Head(path, bindHandler(fn))
	r.setOperation(path, http.MethodHead, op)
}

// Options registers a documented OPTIONS route.
func (r *Router) Options[I any, O Responder](path string, fn func(Ctx[I]) (O, error), op Op) {
	r.r.Options(path, bindHandler(fn))
	r.setOperation(path, http.MethodOptions, op)
}

// Connect registers a CONNECT route.
func (r *Router) Connect[I any, O Responder](path string, fn func(Ctx[I]) (O, error)) {
	r.r.Connect(path, bindHandler(fn))
}

// Trace registers a documented TRACE route.
func (r *Router) Trace[I any, O Responder](path string, fn func(Ctx[I]) (O, error), op Op) {
	r.r.Trace(path, bindHandler(fn))
	r.setOperation(path, http.MethodTrace, op)
}

// Query registers a QUERY route.
func (r *Router) Query[I any, O Responder](path string, fn func(Ctx[I]) (O, error)) {
	r.r.Query(path, bindHandler(fn))
}

func (r *Router) setOperation(path, method string, op Op) {
	if r.oapi.Paths == nil {
		r.oapi.Paths = Paths{}
	}

	item, ok := r.oapi.Paths[path]
	if !ok || item.Value == nil {
		item = RefT[PathItem]{Value: &PathItem{}}
	}

	value := null.ValueFrom(op.OpenAPIOperation())

	switch method {
	case http.MethodGet:
		item.Value.Get = value
	case http.MethodPost:
		item.Value.Post = value
	case http.MethodPut:
		item.Value.Put = value
	case http.MethodPatch:
		item.Value.Patch = value
	case http.MethodDelete:
		item.Value.Delete = value
	case http.MethodHead:
		item.Value.Head = value
	case http.MethodOptions:
		item.Value.Options = value
	case http.MethodTrace:
		item.Value.Trace = value
	default:
		return
	}

	r.oapi.Paths[path] = item
}

func bindHandler[I any, O Responder](fn func(Ctx[I]) (O, error)) httpx.ReterHandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) error {
		var data I
		if err := bind(req, &data); err != nil {
			return err
		}

		out, err := fn(Ctx[I]{w: w, r: req, data: data})
		if err != nil {
			return err
		}

		return out.WriteResponse(w)
	}
}

func bind(r *http.Request, dst any) error {
	rv := reflect.ValueOf(dst)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return fmt.Errorf("oas: bind target must be a non-nil pointer")
	}

	v, ok := reflectx.StructValue(dst)
	if !ok {
		return nil
	}

	query := r.URL.Query()

	t := v.Type()
	for i := range t.NumField() {
		sf := t.Field(i)
		fv := v.Field(i)
		if !fv.CanSet() {
			continue
		}

		if name, ok := reflectx.GetTagValueAs[string](sf, "path"); ok {
			if err := reflectx.SetValue(fv, r.PathValue(name)); err != nil {
				return fmt.Errorf("oas: path %q: %w", name, err)
			}
		}

		if name, ok := reflectx.GetTagValueAs[string](sf, "query"); ok {
			if raw := query.Get(name); raw != "" {
				if err := reflectx.SetValue(fv, raw); err != nil {
					return fmt.Errorf("oas: query %q: %w", name, err)
				}
			}
		}

		if name, ok := reflectx.GetTagValueAs[string](sf, "header"); ok {
			if raw := r.Header.Get(name); raw != "" {
				if err := reflectx.SetValue(fv, raw); err != nil {
					return fmt.Errorf("oas: header %q: %w", name, err)
				}
			}
		}

		if name, ok := reflectx.GetTagValueAs[string](sf, "cookie"); ok {
			if c, err := r.Cookie(name); err == nil && c.Value != "" {
				if err := reflectx.SetValue(fv, c.Value); err != nil {
					return fmt.Errorf("oas: cookie %q: %w", name, err)
				}
			}
		}

		if parse, ok := reflectx.GetTagValueAs[string](sf, "parse"); ok {
			switch parse {
			case "json":
				defer r.Body.Close()
				if err := json.UnmarshalRead(r.Body, fv.Addr().Interface()); err != nil {
					return fmt.Errorf("oas: decode json body: %w", err)
				}
			case "form":
				form, ok := reflectx.IndirectValueAlloc(fv)
				if !ok || form.Kind() != reflect.Struct {
					break
				}

				formType := form.Type()
				for j := range formType.NumField() {
					sf := formType.Field(j)
					fv := form.Field(j)
					if !fv.CanSet() {
						continue
					}

					name, ok := reflectx.GetTagValueAs[string](sf, "form")
					if !ok {
						continue
					}

					if err := bindFormValue(r, fv, name); err != nil {
						return err
					}
				}
			case "raw":
				defer r.Body.Close()

				data, err := io.ReadAll(r.Body)
				if err != nil {
					return fmt.Errorf("oas: read raw body: %w", err)
				}

				if err := reflectx.SetValue(fv, data); err != nil {
					return fmt.Errorf("oas: raw body: %w", err)
				}
			}
		}
	}

	return nil
}

func bindFormValue(r *http.Request, fv reflect.Value, name string) error {
	if reflectx.IsByteSlices(fv) {
		data, err := formFileBytes(r, name)
		if err != nil {
			return err
		}

		if err := reflectx.SetValue(fv, data); err != nil {
			return fmt.Errorf("oas: form file %q: %w", name, err)
		}

		return nil
	}

	formValue := r.PostFormValue(name)
	if formValue == "" {
		formValue = r.FormValue(name)
	}

	if formValue == "" {
		return nil
	}

	if err := reflectx.SetValue(fv, formValue); err != nil {
		return fmt.Errorf("oas: form %q: %w", name, err)
	}

	return nil
}

func formFileBytes(r *http.Request, name string) ([]byte, error) {
	f, _, err := r.FormFile(name)
	if errors.Is(err, http.ErrMissingFile) || errors.Is(err, http.ErrNotMultipart) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("oas: form file %q: %w", name, err)
	}

	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		return nil, fmt.Errorf("oas: read form file %q: %w", name, err)
	}

	return data, nil
}
