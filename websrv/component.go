package websrv

import "net/http"

// RequestTransformer used by the request data struct to insert from the http.Request.
type RequestTransformer interface {
	Transform(*http.Request) error
}
