package middleware

import (
	"net/http"
	"strconv"
	"strings"

	"backend/platform/router"
	"backend/platform/terrors"
)

var (
	defaultCORSMethods = []string{
		http.MethodGet,
		http.MethodPost,
		http.MethodPut,
		http.MethodPatch,
		http.MethodDelete,
		http.MethodHead,
		http.MethodOptions,
	}
	defaultCORSHeaders = []string{
		"Accept",
		"Authorization",
		"Content-Type",
	}
)

// CORSConfig configures the CORS middleware. AllowedOrigins is an explicit
// allow-list, except that "*" permits any origin. Using "*" together with
// AllowCredentials panics at construction time.
//
// Empty AllowedMethods defaults to GET, POST, PUT, PATCH, DELETE, HEAD, OPTIONS.
// Empty AllowedHeaders defaults to Accept, Authorization, Content-Type.
type CORSConfig struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	ExposedHeaders   []string
	AllowCredentials bool
	MaxAge           int // seconds; omitted from responses when <= 0
}

// CORS applies the configured cross-origin policy and handles preflight
// requests before they reach the mux.
func CORS(cfg CORSConfig) router.Middleware {
	allowedOrigins := make(map[string]struct{}, len(cfg.AllowedOrigins))
	wildcardOrigin := false
	for _, origin := range cfg.AllowedOrigins {
		origin = strings.TrimSpace(origin)
		switch origin {
		case "":
			continue
		case "*":
			wildcardOrigin = true
		default:
			allowedOrigins[strings.ToLower(origin)] = struct{}{}
		}
	}
	if wildcardOrigin && cfg.AllowCredentials {
		panic("middleware: CORS wildcard origin cannot be combined with AllowCredentials")
	}

	methods := cfg.AllowedMethods
	if len(methods) == 0 {
		methods = defaultCORSMethods
	}
	allowedMethods := make(map[string]struct{}, len(methods))
	methodList := make([]string, 0, len(methods))
	for _, method := range methods {
		method = strings.ToUpper(strings.TrimSpace(method))
		if method == "" {
			continue
		}
		if _, exists := allowedMethods[method]; exists {
			continue
		}
		allowedMethods[method] = struct{}{}
		methodList = append(methodList, method)
	}

	headers := cfg.AllowedHeaders
	if len(headers) == 0 {
		headers = defaultCORSHeaders
	}
	allowedHeaders := make(map[string]struct{}, len(headers))
	headerList := make([]string, 0, len(headers))
	wildcardHeader := false
	for _, header := range headers {
		header = strings.TrimSpace(header)
		if header == "" {
			continue
		}
		if header == "*" {
			wildcardHeader = true
			continue
		}
		key := strings.ToLower(header)
		if _, exists := allowedHeaders[key]; exists {
			continue
		}
		allowedHeaders[key] = struct{}{}
		headerList = append(headerList, header)
	}

	allowOriginValue := "*"
	if !wildcardOrigin {
		allowOriginValue = ""
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin == "" {
				next.ServeHTTP(w, r)
				return
			}

			preflight := r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != ""
			if !wildcardOrigin {
				addVary(w.Header(), "Origin")
			}

			_, originAllowed := allowedOrigins[strings.ToLower(origin)]
			if !wildcardOrigin && !originAllowed {
				if preflight {
					router.WriteError(w, terrors.ErrCORSOriginNotAllowed().Errorf("origin is not allowed"))
					return
				}
				next.ServeHTTP(w, r)
				return
			}

			if allowOriginValue == "*" {
				w.Header().Set("Access-Control-Allow-Origin", "*")
			} else {
				w.Header().Set("Access-Control-Allow-Origin", origin)
			}
			if cfg.AllowCredentials {
				w.Header().Set("Access-Control-Allow-Credentials", "true")
			}
			if len(cfg.ExposedHeaders) > 0 {
				w.Header().Set("Access-Control-Expose-Headers", strings.Join(cfg.ExposedHeaders, ", "))
			}

			if preflight {
				handlePreflight(w, r, cfg, allowedMethods, methodList, allowedHeaders, headerList, wildcardHeader)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func handlePreflight(
	w http.ResponseWriter,
	r *http.Request,
	cfg CORSConfig,
	allowedMethods map[string]struct{},
	methodList []string,
	allowedHeaders map[string]struct{},
	headerList []string,
	wildcardHeader bool,
) {
	addVary(w.Header(), "Access-Control-Request-Method", "Access-Control-Request-Headers")

	requestedMethod := strings.ToUpper(strings.TrimSpace(r.Header.Get("Access-Control-Request-Method")))
	if _, ok := allowedMethods[requestedMethod]; !ok {
		router.WriteError(w, terrors.ErrCORSMethodNotAllowed().Errorf("requested method is not allowed"))
		return
	}

	requestedHeaders := parseHeaderList(r.Header.Get("Access-Control-Request-Headers"))
	if !wildcardHeader {
		for _, header := range requestedHeaders {
			if _, ok := allowedHeaders[strings.ToLower(header)]; !ok {
				router.WriteError(w, terrors.ErrCORSHeaderNotAllowed().Errorf("requested header is not allowed"))
				return
			}
		}
	}

	w.Header().Set("Access-Control-Allow-Methods", strings.Join(methodList, ", "))
	switch {
	case wildcardHeader && len(requestedHeaders) > 0:
		w.Header().Set("Access-Control-Allow-Headers", strings.Join(requestedHeaders, ", "))
	case len(headerList) > 0:
		w.Header().Set("Access-Control-Allow-Headers", strings.Join(headerList, ", "))
	}
	if cfg.MaxAge > 0 {
		w.Header().Set("Access-Control-Max-Age", strconv.Itoa(cfg.MaxAge))
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseHeaderList(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	headers := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			headers = append(headers, part)
		}
	}
	return headers
}

func addVary(h http.Header, values ...string) {
	var merged []string
	seen := make(map[string]struct{})
	add := func(value string) {
		value = strings.TrimSpace(value)
		if value == "" {
			return
		}
		key := strings.ToLower(value)
		if _, exists := seen[key]; exists {
			return
		}
		seen[key] = struct{}{}
		merged = append(merged, value)
	}

	for _, line := range h.Values("Vary") {
		for _, value := range strings.Split(line, ",") {
			add(value)
		}
	}
	for _, value := range values {
		add(value)
	}
	if len(merged) > 0 {
		h.Set("Vary", strings.Join(merged, ", "))
	}
}
