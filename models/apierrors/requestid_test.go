package apierrors

import (
	"net/http"
	"testing"
)

func TestRequestID(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "https://pipeshub.example/api", nil)
	req.Header.Set("x-request-id", "sdk-go-sent")
	answered := &http.Response{Header: http.Header{"X-Request-Id": {"sdk-go-answered"}}, Request: req}
	if got := NewAPIError("boom", 500, "", answered).RequestID(); got != "sdk-go-answered" {
		t.Fatalf("answered: %q", got)
	}
	if got := NewAPIError("boom", 500, "", &http.Response{Header: http.Header{}, Request: req}).RequestID(); got != "sdk-go-sent" {
		t.Fatalf("sent: %q", got)
	}
	if got := (*APIError)(nil).RequestID(); got != "" {
		t.Fatalf("nil: %q", got)
	}
}
