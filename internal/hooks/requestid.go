// Stamp an x-request-id trace header onto every outbound SDK request.

package hooks

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
)

const requestIDHeader = "x-request-id"

type RequestIDHook struct{}

var _ beforeRequestHook = (*RequestIDHook)(nil)

func (h *RequestIDHook) BeforeRequest(hookCtx BeforeRequestContext, req *http.Request) (*http.Request, error) {
	if req.Header.Get(requestIDHeader) != "" {
		return req, nil
	}
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return req, nil
	}
	// No user id in it: PipesHub writes this id on every log line.
	req.Header.Set(requestIDHeader, "sdk-go-"+hex.EncodeToString(buf))
	return req, nil
}
