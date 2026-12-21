package apierrors

// Hand-written, next to the generated APIError, so regeneration keeps it.

// RequestID is the id PipesHub logged the failed request under, to quote when
// reporting it: the one it answered with, else the one the request was sent with.
func (e *APIError) RequestID() string {
	if e == nil || e.RawResponse == nil {
		return ""
	}
	if id := e.RawResponse.Header.Get("x-request-id"); id != "" {
		return id
	}
	if e.RawResponse.Request != nil {
		return e.RawResponse.Request.Header.Get("x-request-id")
	}
	return ""
}
