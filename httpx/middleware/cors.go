package middleware

import (
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/samuelsih/golib/httpx"
)

// CORSCfg configures the CORS middleware.
type CORSCfg struct {
	// AllowOrigins lists the allowed origins. "*" allows any origin. An empty
	// list allows none.
	AllowOrigins []string

	// AllowMethods lists the methods that CORS returns in preflight responses.
	// It defaults to GET, HEAD, and POST.
	AllowMethods []string

	// AllowHeaders lists the headers that CORS returns in preflight responses.
	// It defaults to the requested headers.
	AllowHeaders []string

	// ExposedHeaders lists the response headers that browser scripts can read.
	ExposedHeaders []string

	// AllowCredentials permits cookies and HTTP authentication.
	AllowCredentials bool

	// MaxAge is the preflight cache time. The zero value omits the header.
	// Use MaxAgeZero to send 0. Use MaxAgeSeconds to send a positive value.
	MaxAge MaxAge
}

// MaxAge controls the Access-Control-Max-Age preflight header. The zero value
// omits the header.
type MaxAge struct {
	seconds int
	send    bool
}

func (m MaxAge) headerValue() (string, bool) {
	if !m.send {
		return "", false
	}

	return strconv.Itoa(m.seconds), true
}

// MaxAgeZero returns a MaxAge that sends 0 seconds. This disables preflight
// caching.
func MaxAgeZero() MaxAge {
	return MaxAge{send: true}
}

// MaxAgeSeconds returns a MaxAge that sends the given number of seconds. It
// panics when seconds is not positive.
func MaxAgeSeconds(seconds int) MaxAge {
	if seconds <= 0 {
		panic("middleware: MaxAgeSeconds: seconds must be positive")
	}

	return MaxAge{seconds: seconds, send: true}
}

// CORS allows cross-origin requests from the configured origins.
// It panics when AllowCredentials is true and AllowOrigins contains "*".
func CORS(cfg CORSCfg) httpx.Middleware {
	allowAllOrigins := slices.Contains(cfg.AllowOrigins, "*")
	if cfg.AllowCredentials && allowAllOrigins {
		panic("middleware: CORS: AllowCredentials = true cannot be used with wildcard AllowOrigins")
	}

	allowMethods := strings.Join(cfg.AllowMethods, ", ")
	if allowMethods == "" {
		allowMethods = "GET, HEAD, POST"
	}

	allowHeaders := strings.Join(cfg.AllowHeaders, ", ")
	exposedHeaders := strings.Join(cfg.ExposedHeaders, ", ")
	maxAge, sendMaxAge := cfg.MaxAge.headerValue()

	return func(next httpx.HandlerFunc) httpx.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) error {
			origin := r.Header.Get("Origin")
			if origin == "" {
				return next(w, r)
			}

			originAllowed := allowAllOrigins || slices.Contains(cfg.AllowOrigins, origin)
			if !originAllowed {
				return next(w, r)
			}

			header := w.Header()
			header.Add("Vary", "Origin")

			if allowAllOrigins {
				header.Set("Access-Control-Allow-Origin", "*")
			} else {
				header.Set("Access-Control-Allow-Origin", origin)
			}

			if cfg.AllowCredentials {
				header.Set("Access-Control-Allow-Credentials", "true")
			}

			isPreflight := r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != ""
			if !isPreflight {
				if exposedHeaders != "" {
					header.Set("Access-Control-Expose-Headers", exposedHeaders)
				}

				return next(w, r)
			}

			header.Add("Vary", "Access-Control-Request-Method")
			header.Add("Vary", "Access-Control-Request-Headers")
			header.Set("Access-Control-Allow-Methods", allowMethods)

			if allowHeaders != "" {
				header.Set("Access-Control-Allow-Headers", allowHeaders)
			} else if requested := r.Header.Get("Access-Control-Request-Headers"); requested != "" {
				header.Set("Access-Control-Allow-Headers", requested)
			}

			if sendMaxAge {
				header.Set("Access-Control-Max-Age", maxAge)
			}

			w.WriteHeader(http.StatusNoContent)

			return nil
		}
	}
}
