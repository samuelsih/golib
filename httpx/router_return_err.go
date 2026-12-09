package httpx

import (
	"errors"
	"net/http"
	"slices"

	"github.com/samuelsih/golib/httpx/pbd"
)

type (
	HandlerFunc  func(w http.ResponseWriter, r *http.Request) error
	Middleware   func(HandlerFunc) HandlerFunc
	ErrorHandler func(w http.ResponseWriter, r *http.Request, err error)
)

func defaultErrorHandler(w http.ResponseWriter, _ *http.Request, err error) {
	if problem, ok := errors.AsType[pbd.Problem](err); ok {
		_ = problem.Write(w)
		return
	}

	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}

func defaultNotFound(w http.ResponseWriter, r *http.Request) error {
	http.NotFound(w, r)
	return nil
}

// Router wraps http.ServeMux and runs handlers that return an error.
type Router struct {
	*http.ServeMux
	middlewares  []Middleware
	notFound     HandlerFunc
	errorHandler ErrorHandler
}

func NewRouter() *Router {
	return &Router{
		ServeMux:     http.NewServeMux(),
		middlewares:  make([]Middleware, 0),
		notFound:     defaultNotFound,
		errorHandler: defaultErrorHandler,
	}
}

func (r *Router) NotFound(fn HandlerFunc) {
	r.notFound = fn
}

func (r *Router) ErrorHandler(e ErrorHandler) {
	r.errorHandler = e
}

func (r *Router) Use(mws ...Middleware) {
	r.middlewares = append(r.middlewares, mws...)
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	_, pattern := r.Handler(req)

	if pattern == "" {
		r.wrap(r.notFound, nil).ServeHTTP(w, req)
		return
	}

	r.ServeMux.ServeHTTP(w, req)
}

func (r *Router) Group(fn func(r *Router)) {
	fn(&Router{
		ServeMux:     r.ServeMux,
		middlewares:  slices.Clone(r.middlewares),
		notFound:     r.notFound,
		errorHandler: r.errorHandler,
	})
}

func (r *Router) Get(path string, fn HandlerFunc, mws ...Middleware) {
	r.handle(http.MethodGet, path, fn, mws)
}

func (r *Router) Post(path string, fn HandlerFunc, mws ...Middleware) {
	r.handle(http.MethodPost, path, fn, mws)
}

func (r *Router) Put(path string, fn HandlerFunc, mws ...Middleware) {
	r.handle(http.MethodPut, path, fn, mws)
}

func (r *Router) Patch(path string, fn HandlerFunc, mws ...Middleware) {
	r.handle(http.MethodPatch, path, fn, mws)
}

func (r *Router) Delete(path string, fn HandlerFunc, mws ...Middleware) {
	r.handle(http.MethodDelete, path, fn, mws)
}

func (r *Router) Head(path string, fn HandlerFunc, mws ...Middleware) {
	r.handle(http.MethodHead, path, fn, mws)
}

func (r *Router) Options(path string, fn HandlerFunc, mws ...Middleware) {
	r.handle(http.MethodOptions, path, fn, mws)
}

func (r *Router) Connect(path string, fn HandlerFunc, mws ...Middleware) {
	r.handle(http.MethodConnect, path, fn, mws)
}

func (r *Router) Trace(path string, fn HandlerFunc, mws ...Middleware) {
	r.handle(http.MethodTrace, path, fn, mws)
}

func (r *Router) Query(path string, fn HandlerFunc, mws ...Middleware) {
	r.handle("QUERY", path, fn, mws)
}

func (r *Router) handle(method, path string, fn HandlerFunc, mws []Middleware) {
	r.Handle(method+" "+path, r.wrap(fn, mws))
}

func (r *Router) wrap(fn HandlerFunc, mws []Middleware) http.Handler {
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
			handleErr = defaultErrorHandler
		}

		handleErr(w, req, err)
	})
}
