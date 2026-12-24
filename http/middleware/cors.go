package middleware

import (
	"net/http"
	"net/url"
	"strings"
)

// CORSRule allows Origins to call the routes under Prefix, and only them.
type CORSRule struct {
	Prefix  string
	Origins []string
}

// CORS lets the browser frontends call the API from their own origins. Each
// frontend reaches only its own routes:
//
//   - a request whose path starts with a rule's Prefix accepts only that rule's
//     Origins (the longest matching prefix wins);
//   - every other path accepts defaultOrigins (the staff console).
//
// When allowLocalhost is true (APP_ENV=local), any http://localhost:<port> or
// http://127.0.0.1:<port> origin is allowed on every path as well.
// Preflight (OPTIONS) requests from an allowed origin are answered here with 204.
func CORS(defaultOrigins []string, rules []CORSRule, allowLocalhost bool) func(http.Handler) http.Handler {
	type rule struct {
		prefix  string
		allowed map[string]struct{}
	}
	compiled := make([]rule, 0, len(rules))
	for _, r := range rules {
		if r.Prefix != "" {
			compiled = append(compiled, rule{prefix: r.Prefix, allowed: originSet(r.Origins)})
		}
	}
	fallback := originSet(defaultOrigins)

	allowedFor := func(path string) map[string]struct{} {
		best, bestLen := fallback, -1
		for _, r := range compiled {
			if strings.HasPrefix(path, r.prefix) && len(r.prefix) > bestLen {
				best, bestLen = r.allowed, len(r.prefix)
			}
		}
		return best
	}

	isLocalhost := func(origin string) bool {
		u, err := url.Parse(origin)
		if err != nil || u.Scheme != "http" {
			return false
		}
		host := u.Hostname()
		return host == "localhost" || host == "127.0.0.1"
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Add("Vary", "Origin")
			origin := r.Header.Get("Origin")
			if origin == "" {
				next.ServeHTTP(w, r)
				return
			}
			_, ok := allowedFor(r.URL.Path)[origin]
			if !ok && !(allowLocalhost && isLocalhost(origin)) {
				next.ServeHTTP(w, r)
				return
			}

			h.Set("Access-Control-Allow-Origin", origin)

			if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
				h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
				h.Set("Access-Control-Max-Age", "600")
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func originSet(origins []string) map[string]struct{} {
	set := make(map[string]struct{}, len(origins))
	for _, o := range origins {
		if o = strings.TrimRight(strings.TrimSpace(o), "/"); o != "" {
			set[o] = struct{}{}
		}
	}
	return set
}
