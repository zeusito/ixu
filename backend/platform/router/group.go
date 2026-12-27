package router

import (
	"net/http"
	"strings"
)

// Group registers routes under a shared path prefix with shared middleware.
type Group struct {
	router     *Router
	prefix     string
	middleware []Middleware
}

// Group creates a route group with the given prefix and middleware.
//
// Middleware order for a route is: router globals, parent groups, this group,
// route middleware. The first middleware is outermost.
func (rt *Router) Group(prefix string, middlewares ...Middleware) *Group {
	return &Group{
		router:     rt,
		prefix:     normalizeGroupPrefix(prefix),
		middleware: append([]Middleware(nil), middlewares...),
	}
}

// Group creates a nested route group.
func (g *Group) Group(prefix string, middlewares ...Middleware) *Group {
	return &Group{
		router:     g.router,
		prefix:     joinGroupPrefix(g.prefix, normalizeGroupPrefix(prefix)),
		middleware: append(append([]Middleware(nil), g.middleware...), middlewares...),
	}
}

// Handle registers handler for a path relative to the group prefix.
func (g *Group) Handle(pattern string, handler http.Handler, middlewares ...Middleware) {
	requireGroupPath(pattern)
	g.router.Handle(g.prefix+pattern, handler, g.withMiddleware(middlewares)...)
}

// HandleFunc registers handlerFunc for a path relative to the group prefix.
func (g *Group) HandleFunc(pattern string, handler http.HandlerFunc, middlewares ...Middleware) {
	if handler == nil {
		panic("router: nil handler")
	}
	g.Handle(pattern, handler, middlewares...)
}

// Get registers a GET handler under the group.
func (g *Group) Get(path string, handler http.HandlerFunc, middlewares ...Middleware) {
	g.handleMethod(http.MethodGet, path, handler, middlewares...)
}

// Post registers a POST handler under the group.
func (g *Group) Post(path string, handler http.HandlerFunc, middlewares ...Middleware) {
	g.handleMethod(http.MethodPost, path, handler, middlewares...)
}

// Put registers a PUT handler under the group.
func (g *Group) Put(path string, handler http.HandlerFunc, middlewares ...Middleware) {
	g.handleMethod(http.MethodPut, path, handler, middlewares...)
}

// Patch registers a PATCH handler under the group.
func (g *Group) Patch(path string, handler http.HandlerFunc, middlewares ...Middleware) {
	g.handleMethod(http.MethodPatch, path, handler, middlewares...)
}

// Delete registers a DELETE handler under the group.
func (g *Group) Delete(path string, handler http.HandlerFunc, middlewares ...Middleware) {
	g.handleMethod(http.MethodDelete, path, handler, middlewares...)
}

// Head registers a HEAD handler under the group.
func (g *Group) Head(path string, handler http.HandlerFunc, middlewares ...Middleware) {
	g.handleMethod(http.MethodHead, path, handler, middlewares...)
}

// Options registers an OPTIONS handler under the group.
func (g *Group) Options(path string, handler http.HandlerFunc, middlewares ...Middleware) {
	g.handleMethod(http.MethodOptions, path, handler, middlewares...)
}

func (g *Group) handleMethod(method, path string, handler http.HandlerFunc, middlewares ...Middleware) {
	requireGroupPath(path)
	if handler == nil {
		panic("router: nil handler")
	}
	g.router.Handle(methodPattern(method, g.prefix+path), handler, g.withMiddleware(middlewares)...)
}

func (g *Group) withMiddleware(routeMiddleware []Middleware) []Middleware {
	mws := make([]Middleware, 0, len(g.middleware)+len(routeMiddleware))
	mws = append(mws, g.middleware...)
	mws = append(mws, routeMiddleware...)
	return mws
}

func requireGroupPath(path string) {
	if path == "" || path[0] != '/' {
		panic("router: group path must start with '/'")
	}
}

func normalizeGroupPrefix(prefix string) string {
	if prefix == "" || prefix == "/" {
		return ""
	}
	if prefix[0] != '/' {
		panic("router: group prefix must start with '/'")
	}
	return strings.TrimRight(prefix, "/")
}

func joinGroupPrefix(parent, child string) string {
	if parent == "" {
		return child
	}
	if child == "" {
		return parent
	}
	return parent + child
}
