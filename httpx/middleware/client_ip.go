package middleware

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"strings"

	"github.com/samuelsih/golib/httpx"
)

type ctxKeyClientIP int

// ClientIPKey is the context key for the client IP.
const ClientIPKey ctxKeyClientIP = 0

// ClientIPFromRemoteAddr stores the client IP from http.Request.RemoteAddr in
// the request context. Read it with GetClientIP.
func ClientIPFromRemoteAddr() httpx.Middleware {
	return func(next httpx.HandlerFunc) httpx.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) error {
			if ip := extractClientIPFromRemoteAddr(r); ip != "" {
				r = r.WithContext(context.WithValue(r.Context(), ClientIPKey, ip))
			}

			return next(w, r)
		}
	}
}

// ClientIPFromHeader stores the client IP from the last value of header in the
// request context. Empty trustedIPPrefixes trusts every peer; peers outside the
// list use RemoteAddr. Read it with GetClientIP. Adapted from https://go-chi.io/#/pages/client_ip.
func ClientIPFromHeader(header string, trustedIPPrefixes ...string) httpx.Middleware {
	prefixes := make([]netip.Prefix, 0, len(trustedIPPrefixes))
	for _, cidr := range trustedIPPrefixes {
		prefix, err := netip.ParsePrefix(cidr)
		if err != nil {
			return func(next httpx.HandlerFunc) httpx.HandlerFunc { return next }
		}

		prefixes = append(prefixes, prefix)
	}

	return func(next httpx.HandlerFunc) httpx.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) error {
			if ip := extractClientIPFromHeader(r, header, prefixes); ip != "" {
				r = r.WithContext(context.WithValue(r.Context(), ClientIPKey, ip))
			}

			return next(w, r)
		}
	}
}

// GetClientIP returns the client IP stored in the request context, or "".
func GetClientIP(r *http.Request) string {
	ip, _ := r.Context().Value(ClientIPKey).(string)
	return ip
}

func extractClientIPFromRemoteAddr(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}

	ip, err := netip.ParseAddr(host)
	if err == nil {
		return ip.Unmap().String()
	}

	return ""
}

func extractClientIPFromHeader(r *http.Request, header string, trustedIPPrefixes []netip.Prefix) string {
	if len(trustedIPPrefixes) > 0 {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			host = r.RemoteAddr
		}

		peer, err := netip.ParseAddr(host)
		if err != nil {
			return ""
		}
		peer = peer.Unmap()

		trusted := false
		for _, prefix := range trustedIPPrefixes {
			if prefix.Contains(peer.WithZone("")) {
				trusted = true
				break
			}
		}
		if !trusted {
			return peer.String()
		}
	}

	values := r.Header.Values(header)
	if len(values) == 0 {
		return ""
	}

	ip, err := netip.ParseAddr(strings.TrimSpace(values[len(values)-1]))
	if err != nil {
		return ""
	}

	return ip.Unmap().WithZone("").String()
}
