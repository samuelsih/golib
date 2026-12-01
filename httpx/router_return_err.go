package httpx

import (
	"errors"
	"net/http"
	"slices"

	"github.com/samuelsih/golib/httpx/pbd"
)

type (
	ReterHandlerFunc  func(w http.ResponseWriter, r *http.Request) error
	ReterMiddleware   func(ReterHandlerFunc) ReterHandlerFunc
	ReterErrorHandler func(w http.ResponseWriter, r *http.Request, err error)
)

func defaultReterErrorHandler(w http.ResponseWriter, _ *http.Request, err error) {
	if problem, ok := errors.AsType[*pbd.Problem](err); ok {
		_ = problem.Write(w)
		return
	}

	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}

func defaultReterNotFound(w http.ResponseWriter, r *http.Request) error {
	http.NotFound(w, r)
	return nil
}

// Reter = Return error
type ReterRouter struct {
	*http.ServeMux
	middlewares  []ReterMiddleware
	notFound     ReterHandlerFunc
	errorHandler ReterErrorHandler
}

func NewReterRouter() *ReterRouter {
	return &ReterRouter{
		ServeMux:     http.NewServeMux(),
		middlewares:  make([]ReterMiddleware, 0),
		notFound:     defaultReterNotFound,
		errorHandler: defaultReterErrorHandler,
	}
}

func (r *ReterRouter) NotFound(fn ReterHandlerFunc) {
	r.notFound = fn
}

func (r *ReterRouter) Use(mws ...ReterMiddleware) {
	r.middlewares = append(r.middlewares, mws...)
}

func (r *ReterRouter) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	_, pattern := r.Handler(req)

	if pattern == "" {
		r.wrap(r.notFound, nil).ServeHTTP(w, req)
		return
	}

	r.ServeMux.ServeHTTP(w, req)
}

func (r *ReterRouter) Group(fn func(r *ReterRouter)) {
	fn(&ReterRouter{
		ServeMux:     r.ServeMux,
		middlewares:  slices.Clone(r.middlewares),
		notFound:     r.notFound,
		errorHandler: r.errorHandler,
	})
}

func (r *ReterRouter) Get(path string, fn ReterHandlerFunc, mws ...ReterMiddleware) {
	r.handle(http.MethodGet, path, fn, mws)
}

func (r *ReterRouter) Post(path string, fn ReterHandlerFunc, mws ...ReterMiddleware) {
	r.handle(http.MethodPost, path, fn, mws)
}

func (r *ReterRouter) Put(path string, fn ReterHandlerFunc, mws ...ReterMiddleware) {
	r.handle(http.MethodPut, path, fn, mws)
}

func (r *ReterRouter) Patch(path string, fn ReterHandlerFunc, mws ...ReterMiddleware) {
	r.handle(http.MethodPatch, path, fn, mws)
}

func (r *ReterRouter) Delete(path string, fn ReterHandlerFunc, mws ...ReterMiddleware) {
	r.handle(http.MethodDelete, path, fn, mws)
}

func (r *ReterRouter) Head(path string, fn ReterHandlerFunc, mws ...ReterMiddleware) {
	r.handle(http.MethodHead, path, fn, mws)
}

func (r *ReterRouter) Options(path string, fn ReterHandlerFunc, mws ...ReterMiddleware) {
	r.handle(http.MethodOptions, path, fn, mws)
}

func (r *ReterRouter) Connect(path string, fn ReterHandlerFunc, mws ...ReterMiddleware) {
	r.handle(http.MethodConnect, path, fn, mws)
}

func (r *ReterRouter) Trace(path string, fn ReterHandlerFunc, mws ...ReterMiddleware) {
	r.handle(http.MethodTrace, path, fn, mws)
}

func (r *ReterRouter) Query(path string, fn ReterHandlerFunc, mws ...ReterMiddleware) {
	r.handle("QUERY", path, fn, mws)
}

func (r *ReterRouter) handle(method, path string, fn ReterHandlerFunc, mws []ReterMiddleware) {
	r.Handle(method+" "+path, r.wrap(fn, mws))
}

func (r *ReterRouter) wrap(fn ReterHandlerFunc, mws []ReterMiddleware) http.Handler {
	out := fn

	mws = append(slices.Clone(r.middlewares), mws...)
	slices.Reverse(mws)

	for _, m := range mws {
		out = m(out)
	}

	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		err := out(w, req)
		if err == nil {
			return
		}

		handleErr := r.errorHandler
		if handleErr == nil {
			handleErr = defaultReterErrorHandler
		}

		handleErr(w, req, err)
	})
}
