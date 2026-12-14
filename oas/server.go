package oas

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"net/http"
	urlpath "path"
	"reflect"
	"strings"

	"github.com/samuelsih/golib/httpx"
	"github.com/samuelsih/golib/httpx/pbd"
	"github.com/samuelsih/golib/oas/spotlight"
	"github.com/samuelsih/golib/oaspec"
	"github.com/samuelsih/golib/reflectx"
)

// Router registers handlers on an httpx router.
type Router struct {
	r    *httpx.Router
	oapi *oaspec.OpenAPI
	err  error
}

// New creates a Router with the given OpenAPI info.
func New(info oaspec.Info) Router {
	r := httpx.NewRouter()
	r.ErrorHandler(DefaultErrorHandler())
	r.NotFound(DefaultErrorNotFound())

	doc := oaspec.NewOpenAPI()
	doc.OpenAPI = "3.1.0"
	doc.Info = info

	return Router{
		r:    r,
		oapi: doc,
	}
}

// DefaultErrorHandler writes errors as RFC 9457 problem details.
func DefaultErrorHandler() httpx.ErrorHandler {
	return func(w http.ResponseWriter, r *http.Request, err error) {
		if problem, ok := errors.AsType[pbd.Problem](err); ok {
			_ = problem.Write(w)
			return
		}

		if IsDecodeJSONError(err) {
			_ = pbd.New(http.StatusBadRequest).Write(w)
			return
		}

		if e, ok := errors.AsType[httpx.ValueParseError](err); ok {
			errs := []pbd.ErrorDetail{
				{
					Location: e.Name,
					Message:  "Invalid value",
					Type:     e.Target,
				},
			}

			_ = pbd.New(http.StatusUnprocessableEntity, pbd.WithErrors(errs)).Write(w)
			return
		}

		if serveErr, ok := errors.AsType[ServeContentError](err); ok {
			_ = pbd.New(serveErr.Status).Write(w)
			return
		}

		_ = pbd.New(http.StatusInternalServerError).Write(w)
	}
}

// DefaultErrorNotFound writes 404 as RFC 9457 problem details.
func DefaultErrorNotFound() httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		return pbd.New(http.StatusNotFound).Write(w)
	}
}

// Router returns the underlying httpx router.
func (r *Router) Router() *httpx.Router {
	return r.r
}

// Use appends middlewares to the underlying router.
func (r *Router) Use(middlewares ...httpx.Middleware) {
	r.r.Use(middlewares...)
}

// ServeHTTP delegates to the underlying router.
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.r.ServeHTTP(w, req)
}

// OpenAPIDoc returns the OpenAPI document with all registered operations.
func (r *Router) OpenAPIDoc() (*oaspec.OpenAPI, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.oapi, nil
}

// ServeOpenAPIDoc serves the OpenAPI document and a Stoplight Elements API reference at path.
func (r *Router) ServeOpenAPIDoc(path string) error {
	if !strings.HasPrefix(path, "/") {
		return fmt.Errorf("oas: OpenAPI docs path %q must start with /", path)
	}

	base := urlpath.Clean(path)
	scriptPath := urlpath.Join(base, "spotlight", "web-components.min.js")
	stylePath := urlpath.Join(base, "spotlight", "styles.min.css")
	specPath := urlpath.Join(base, "openapi.json")

	uiPath := base
	if base == "/" {
		uiPath = "/{$}"
	}

	r.r.Get(uiPath, func(w http.ResponseWriter, _ *http.Request) error {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")

		return spotlight.WritePage(w, scriptPath, stylePath, specPath)
	})

	r.r.Get(scriptPath, func(w http.ResponseWriter, _ *http.Request) error {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")

		_, err := spotlight.WriteScript(w)
		return err
	})

	r.r.Get(stylePath, func(w http.ResponseWriter, _ *http.Request) error {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")

		_, err := spotlight.WriteStyles(w)
		return err
	})

	r.r.Get(specPath, func(w http.ResponseWriter, _ *http.Request) error {
		doc, err := r.OpenAPIDoc()
		if err != nil {
			return err
		}

		body, err := json.Marshal(doc)
		if err != nil {
			return err
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")

		_, err = w.Write(body)
		return err
	})

	return nil
}

// Get registers a documented GET route.
func (r *Router) Get[I any, O Responder](path string, fn func(Ctx[I]) (O, error), op Operation) {
	r.r.Get(path, r.bindHandler(fn))
	r.setOperation(path, http.MethodGet, r.operationFor[I, O](op))
}

// Post registers a documented POST route.
func (r *Router) Post[I any, O Responder](path string, fn func(Ctx[I]) (O, error), op Operation) {
	r.r.Post(path, r.bindHandler(fn))
	r.setOperation(path, http.MethodPost, r.operationFor[I, O](op))
}

// Put registers a documented PUT route.
func (r *Router) Put[I any, O Responder](path string, fn func(Ctx[I]) (O, error), op Operation) {
	r.r.Put(path, r.bindHandler(fn))
	r.setOperation(path, http.MethodPut, r.operationFor[I, O](op))
}

// Patch registers a documented PATCH route.
func (r *Router) Patch[I any, O Responder](path string, fn func(Ctx[I]) (O, error), op Operation) {
	r.r.Patch(path, r.bindHandler(fn))
	r.setOperation(path, http.MethodPatch, r.operationFor[I, O](op))
}

// Delete registers a documented DELETE route.
func (r *Router) Delete[I any, O Responder](path string, fn func(Ctx[I]) (O, error), op Operation) {
	r.r.Delete(path, r.bindHandler(fn))
	r.setOperation(path, http.MethodDelete, r.operationFor[I, O](op))
}

// Head registers a documented HEAD route.
func (r *Router) Head[I any, O Responder](path string, fn func(Ctx[I]) (O, error), op Operation) {
	r.r.Head(path, r.bindHandler(fn))
	r.setOperation(path, http.MethodHead, r.operationFor[I, O](op))
}

// Options registers a documented OPTIONS route.
func (r *Router) Options[I any, O Responder](path string, fn func(Ctx[I]) (O, error), op Operation) {
	r.r.Options(path, r.bindHandler(fn))
	r.setOperation(path, http.MethodOptions, r.operationFor[I, O](op))
}

// Connect registers a CONNECT route.
func (r *Router) Connect[I any, O Responder](path string, fn func(Ctx[I]) (O, error)) {
	r.r.Connect(path, r.bindHandler(fn))
}

// Trace registers a documented TRACE route.
func (r *Router) Trace[I any, O Responder](path string, fn func(Ctx[I]) (O, error), op Operation) {
	r.r.Trace(path, r.bindHandler(fn))
	r.setOperation(path, http.MethodTrace, r.operationFor[I, O](op))
}

// Query registers a QUERY route.
func (r *Router) Query[I any, O Responder](path string, fn func(Ctx[I]) (O, error)) {
	r.r.Query(path, r.bindHandler(fn))
}

func (r *Router) operationFor[I any, O Responder](op Operation) *oaspec.Operation {
	operation := op.OpenAPIOperation()

	if componentDefiner, ok := any((*I)(nil)).(RequestDefiner); ok {
		schema := NewReqSchema(componentDefiner)
		if err := schema.Err(); err != nil {
			if r.err == nil {
				r.err = err
			}
		}
		if components := schema.ParameterComponents(); len(components) > 0 {
			if r.oapi.Components.Parameters == nil {
				r.oapi.Components.Parameters = make(map[string]*oaspec.Parameter)
			}
			maps.Copy(r.oapi.Components.Parameters, components)
		}
		operation.Parameters = append(operation.Parameters, schema.ParameterReferences()...)
		if requestBody := schema.RequestBody(); requestBody != nil {
			operation.SetRequestBody(requestBody)
		}
	}

	if componentDefiner, ok := responseDefinerFor[O](); ok {
		r.addResponseComponents(operation, componentDefiner)
	}

	return operation
}

func (r *Router) bindHandler[I any, O Responder](fn func(Ctx[I]) (O, error)) httpx.HandlerFunc {
	_, canTransformRequest := any((*I)(nil)).(RequestTransformer)

	return func(w http.ResponseWriter, req *http.Request) error {
		var data I

		if canTransformRequest {
			if err := any(&data).(RequestTransformer).Transform(req); err != nil {
				return err
			}
		}

		out, err := fn(Ctx[I]{w: w, r: req, data: data})
		if err != nil {
			return err
		}

		if err := transformResponse(&out, w); err != nil {
			return err
		}

		return out.WriteResponse(w, req)
	}
}

func transformResponse[O any](out *O, w http.ResponseWriter) error {
	if transformer, ok := any(out).(ResponseTransformer); ok {
		return transformer.Transform(w)
	}

	if transformer, ok := any(*out).(ResponseTransformer); ok {
		return transformer.Transform(w)
	}

	return nil
}

func responseDefinerFor[O any]() (ResponseDefiner, bool) {
	if definer, ok := any((*O)(nil)).(ResponseDefiner); ok {
		return definer, true
	}

	var value O

	definer, ok := any(value).(ResponseDefiner)

	return definer, ok
}

func (r *Router) addResponseComponents(operation *oaspec.Operation, definer ResponseDefiner) {
	schema := NewRespSchema(definer)
	headers := schema.ToHeaders()
	name := responseComponentName(definer)
	response := schema.ToResponse()

	hasResponse := len(headers) > 0 || name != "" || response.Description != "" || len(response.Content) > 0
	if !hasResponse {
		return
	}

	if len(headers) > 0 {
		if r.oapi.Components.Headers == nil {
			r.oapi.Components.Headers = make(map[string]*oaspec.Header)
		}
		maps.Copy(r.oapi.Components.Headers, headers)
	}

	if name == "" {
		operation.AddResponse(200, response)
		return
	}

	if r.oapi.Components.Responses == nil {
		r.oapi.Components.Responses = make(map[string]*oaspec.Response)
	}
	r.oapi.Components.Responses[name] = response

	ref := &oaspec.Response{Ref: "#/components/responses/" + name}
	operation.AddResponse(200, ref)
}

func responseComponentName(definer ResponseDefiner) string {
	typ := reflectx.Indirect(reflect.TypeOf(definer))
	if typ == nil {
		return ""
	}

	return typ.Name()
}

func (r *Router) setOperation(path, method string, op *oaspec.Operation) {
	r.oapi.AddOperation(oaspec.HttpMethod(strings.ToLower(method)), path, op)
}
