package router

import "net/http"

// Middleware wraps an http.Handler.
type Middleware func(http.Handler) http.Handler

// Chain applies middlewares to h. The first middleware is the outermost and
// runs first on the way in and last on the way out.
func Chain(h http.Handler, middlewares ...Middleware) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		h = middlewares[i](h)
	}
	return h
}

// Router is an http.Handler based on http.ServeMux.
//
// Global middleware is fixed at construction time and wraps the mux, so it also
// runs for requests that end in 404 or 405 responses. Route and group
// middleware only run for matched handlers.
//
// Registration is intended to happen during startup; it is not safe for
// concurrent use with serving requests.
type Router struct {
	mux     *http.ServeMux
	handler http.Handler
}

// New returns a Router with the given global middleware.
func New(middlewares ...Middleware) *Router {
	mux := http.NewServeMux()
	return &Router{
		mux:     mux,
		handler: Chain(mux, middlewares...),
	}
}

func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rt.handler.ServeHTTP(w, r)
}

// Handle registers handler for a ServeMux pattern such as
// "GET /users/{id}" or "/health". Route middleware runs after global
// middleware, with the first listed middleware outermost.
func (rt *Router) Handle(pattern string, handler http.Handler, middlewares ...Middleware) {
	if handler == nil {
		panic("router: nil handler")
	}
	rt.mux.Handle(pattern, Chain(handler, middlewares...))
}

// HandleFunc registers handlerFunc for a ServeMux pattern.
func (rt *Router) HandleFunc(pattern string, handler http.HandlerFunc, middlewares ...Middleware) {
	if handler == nil {
		panic("router: nil handler")
	}
	rt.Handle(pattern, handler, middlewares...)
}

// Get registers a GET handler. ServeMux also matches HEAD requests against GET patterns.
func (rt *Router) Get(path string, handler http.HandlerFunc, middlewares ...Middleware) {
	rt.HandleFunc(methodPattern(http.MethodGet, path), handler, middlewares...)
}

// Post registers a POST handler.
func (rt *Router) Post(path string, handler http.HandlerFunc, middlewares ...Middleware) {
	rt.HandleFunc(methodPattern(http.MethodPost, path), handler, middlewares...)
}

// Put registers a PUT handler.
func (rt *Router) Put(path string, handler http.HandlerFunc, middlewares ...Middleware) {
	rt.HandleFunc(methodPattern(http.MethodPut, path), handler, middlewares...)
}

// Patch registers a PATCH handler.
func (rt *Router) Patch(path string, handler http.HandlerFunc, middlewares ...Middleware) {
	rt.HandleFunc(methodPattern(http.MethodPatch, path), handler, middlewares...)
}

// Delete registers a DELETE handler.
func (rt *Router) Delete(path string, handler http.HandlerFunc, middlewares ...Middleware) {
	rt.HandleFunc(methodPattern(http.MethodDelete, path), handler, middlewares...)
}

// Head registers a HEAD handler.
func (rt *Router) Head(path string, handler http.HandlerFunc, middlewares ...Middleware) {
	rt.HandleFunc(methodPattern(http.MethodHead, path), handler, middlewares...)
}

// Options registers an OPTIONS handler.
func (rt *Router) Options(path string, handler http.HandlerFunc, middlewares ...Middleware) {
	rt.HandleFunc(methodPattern(http.MethodOptions, path), handler, middlewares...)
}

func methodPattern(method, path string) string {
	if path == "" || path[0] != '/' {
		panic("router: path must start with '/'")
	}
	return method + " " + path
}
