package middleware

// Adapted from chi's request ID middleware:
// https://github.com/go-chi/chi/blob/master/middleware/request_id.go

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"math"
	"math/rand/v2"
	"net/http"

	"github.com/samuelsih/golib/httpx"
)

type ctxKeyRequestID int

// RequestIDKey is the context key for the request ID.
const RequestIDKey ctxKeyRequestID = 0

// ReqIDHeader is the header that carries the request ID.
var ReqIDHeader = "X-Request-Id"

// ReqID adds a request ID to the request context. It reuses the incoming
// header value when present and generates a new ID otherwise.
func ReqID() httpx.Middleware {
	return func(next httpx.HandlerFunc) httpx.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) error {
			requestID := r.Header.Get(ReqIDHeader)
			if requestID == "" {
				requestID = GenerateReqID()
			}

			ctx := context.WithValue(r.Context(), RequestIDKey, requestID)

			return next(w, r.WithContext(ctx))
		}
	}
}

// GenerateReqID returns a random 128-bit request ID as 32 lowercase hex characters.
func GenerateReqID() string {
	low := rand.Uint64()
	high := rand.Uint64N(math.MaxInt64) + 1

	var raw [16]byte
	binary.BigEndian.PutUint64(raw[:8], high)
	binary.BigEndian.PutUint64(raw[8:], low)

	var id [32]byte
	hex.Encode(id[:], raw[:])

	return string(id[:])
}

// GetReqID returns the request ID stored in ctx, or an empty string when the
// context is nil or has no request ID.
func GetReqID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}

	reqID, _ := ctx.Value(RequestIDKey).(string)

	return reqID
}
