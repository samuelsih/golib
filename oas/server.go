package oas

import (
	"net/http"

	"github.com/samuelsih/golib/httpx"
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
}

// Post registers a documented POST route.
func (r *Router) Post[I any, O Responder](path string, fn func(Ctx[I]) (O, error), op Op) {
}

// Put registers a documented PUT route.
func (r *Router) Put[I any, O Responder](path string, fn func(Ctx[I]) (O, error), op Op) {
}

// Patch registers a documented PATCH route.
func (r *Router) Patch[I any, O Responder](path string, fn func(Ctx[I]) (O, error), op Op) {
}

// Delete registers a documented DELETE route.
func (r *Router) Delete[I any, O Responder](path string, fn func(Ctx[I]) (O, error), op Op) {
}

// Head registers a documented HEAD route.
func (r *Router) Head[I any, O Responder](path string, fn func(Ctx[I]) (O, error), op Op) {
}

// Options registers a documented OPTIONS route.
func (r *Router) Options[I any, O Responder](path string, fn func(Ctx[I]) (O, error), op Op) {
}

// Connect registers a CONNECT route.
func (r *Router) Connect[I any, O Responder](path string, fn func(Ctx[I]) (O, error)) {
}

// Trace registers a documented TRACE route.
func (r *Router) Trace[I any, O Responder](path string, fn func(Ctx[I]) (O, error), op Op) {
}

// Query registers a QUERY route.
func (r *Router) Query[I any, O Responder](path string, fn func(Ctx[I]) (O, error)) {
}
