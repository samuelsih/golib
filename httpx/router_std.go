package httpx

import (
	"net/http"
	"slices"
)

type Middleware func(http.Handler) http.Handler

type Router struct {
	*http.ServeMux
	middlewares []Middleware
	notFound    http.Handler
}

func NewStdRouter() *Router {
	return &Router{
		ServeMux:    http.NewServeMux(),
		middlewares: make([]Middleware, 0),
		notFound:    http.NotFoundHandler(),
	}
}

func (r *Router) NotFound(f http.Handler) {
	r.notFound = f
}

func (r *Router) Use(mws ...Middleware) {
	r.middlewares = append(r.middlewares, mws...)
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	_, pattern := r.Handler(req)

	if pattern == "" {
		r.wrap(r.notFound.ServeHTTP, nil).ServeHTTP(w, req)
		return
	}

	r.ServeMux.ServeHTTP(w, req)
}

func (r *Router) Group(fn func(r *Router)) {
	fn(&Router{
		ServeMux:    r.ServeMux,
		middlewares: slices.Clone(r.middlewares),
		notFound:    r.notFound,
	})
}

func (r *Router) Get(path string, fn http.HandlerFunc, mws ...Middleware) {
	r.handle(http.MethodGet, path, fn, mws)
}

func (r *Router) Post(path string, fn http.HandlerFunc, mws ...Middleware) {
	r.handle(http.MethodPost, path, fn, mws)
}

func (r *Router) Put(path string, fn http.HandlerFunc, mws ...Middleware) {
	r.handle(http.MethodPut, path, fn, mws)
}

func (r *Router) Patch(path string, fn http.HandlerFunc, mws ...Middleware) {
	r.handle(http.MethodPatch, path, fn, mws)
}

func (r *Router) Delete(path string, fn http.HandlerFunc, mws ...Middleware) {
	r.handle(http.MethodDelete, path, fn, mws)
}

func (r *Router) Head(path string, fn http.HandlerFunc, mws ...Middleware) {
	r.handle(http.MethodHead, path, fn, mws)
}

func (r *Router) Options(path string, fn http.HandlerFunc, mws ...Middleware) {
	r.handle(http.MethodOptions, path, fn, mws)
}

func (r *Router) Connect(path string, fn http.HandlerFunc, mws ...Middleware) {
	r.handle(http.MethodConnect, path, fn, mws)
}

func (r *Router) Trace(path string, fn http.HandlerFunc, mws ...Middleware) {
	r.handle(http.MethodTrace, path, fn, mws)
}

func (r *Router) Query(path string, fn http.HandlerFunc, mws ...Middleware) {
	r.handle("QUERY", path, fn, mws)
}

func (r *Router) handle(method, path string, fn http.HandlerFunc, mx []Middleware) {
	r.Handle(method+" "+path, r.wrap(fn, mx))
}

func (r *Router) wrap(fn http.HandlerFunc, mws []Middleware) http.Handler {
	out := http.Handler(fn)

	mws = append(slices.Clone(r.middlewares), mws...)
	slices.Reverse(mws)

	for _, m := range mws {
		out = m(out)
	}

	return out
}
