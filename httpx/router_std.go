package httpx

import (
	"net/http"
	"slices"
)

type MiddlewareStd func(http.Handler) http.Handler

type RouterStd struct {
	*http.ServeMux
	middlewares []MiddlewareStd
	notFound    http.Handler
}

func NewRouterStd() *RouterStd {
	return &RouterStd{
		ServeMux:    http.NewServeMux(),
		middlewares: make([]MiddlewareStd, 0),
		notFound:    http.NotFoundHandler(),
	}
}

func (r *RouterStd) NotFound(f http.Handler) {
	r.notFound = f
}

func (r *RouterStd) Use(mws ...MiddlewareStd) {
	r.middlewares = append(r.middlewares, mws...)
}

func (r *RouterStd) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	_, pattern := r.Handler(req)

	if pattern == "" {
		r.wrap(r.notFound.ServeHTTP, nil).ServeHTTP(w, req)
		return
	}

	r.ServeMux.ServeHTTP(w, req)
}

func (r *RouterStd) Group(fn func(r *RouterStd)) {
	fn(&RouterStd{
		ServeMux:    r.ServeMux,
		middlewares: slices.Clone(r.middlewares),
		notFound:    r.notFound,
	})
}

func (r *RouterStd) Get(path string, fn http.HandlerFunc, mws ...MiddlewareStd) {
	r.handle(http.MethodGet, path, fn, mws)
}

func (r *RouterStd) Post(path string, fn http.HandlerFunc, mws ...MiddlewareStd) {
	r.handle(http.MethodPost, path, fn, mws)
}

func (r *RouterStd) Put(path string, fn http.HandlerFunc, mws ...MiddlewareStd) {
	r.handle(http.MethodPut, path, fn, mws)
}

func (r *RouterStd) Patch(path string, fn http.HandlerFunc, mws ...MiddlewareStd) {
	r.handle(http.MethodPatch, path, fn, mws)
}

func (r *RouterStd) Delete(path string, fn http.HandlerFunc, mws ...MiddlewareStd) {
	r.handle(http.MethodDelete, path, fn, mws)
}

func (r *RouterStd) Head(path string, fn http.HandlerFunc, mws ...MiddlewareStd) {
	r.handle(http.MethodHead, path, fn, mws)
}

func (r *RouterStd) Options(path string, fn http.HandlerFunc, mws ...MiddlewareStd) {
	r.handle(http.MethodOptions, path, fn, mws)
}

func (r *RouterStd) Connect(path string, fn http.HandlerFunc, mws ...MiddlewareStd) {
	r.handle(http.MethodConnect, path, fn, mws)
}

func (r *RouterStd) Trace(path string, fn http.HandlerFunc, mws ...MiddlewareStd) {
	r.handle(http.MethodTrace, path, fn, mws)
}

func (r *RouterStd) Query(path string, fn http.HandlerFunc, mws ...MiddlewareStd) {
	r.handle("QUERY", path, fn, mws)
}

func (r *RouterStd) handle(method, path string, fn http.HandlerFunc, mx []MiddlewareStd) {
	r.Handle(method+" "+path, r.wrap(fn, mx))
}

func (r *RouterStd) wrap(fn http.HandlerFunc, mws []MiddlewareStd) http.Handler {
	out := http.Handler(fn)

	mws = append(slices.Clone(r.middlewares), mws...)
	slices.Reverse(mws)

	for _, m := range mws {
		out = m(out)
	}

	return out
}
