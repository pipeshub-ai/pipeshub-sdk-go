package hooks

import (
	"encoding/base64"
	"net/http"
	"regexp"
	"strings"
	"testing"
)

func TestRequestIDHasNoUserID(t *testing.T) {
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"userId":"u-secret"}`))
	req, _ := http.NewRequest(http.MethodGet, "https://pipeshub.example/api", nil)
	req.Header.Set("Authorization", "Bearer x."+payload+".y")
	out, _ := (&RequestIDHook{}).BeforeRequest(BeforeRequestContext{}, req)
	id := out.Header.Get("x-request-id")
	if !regexp.MustCompile(`^sdk-go-[0-9a-f]{32}$`).MatchString(id) || strings.Contains(id, "u-secret") {
		t.Fatalf("id %q", id)
	}
}

func TestRequestIDKeepsAnExistingOne(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "https://pipeshub.example/api", nil)
	req.Header.Set("x-request-id", "web-outer")
	out, _ := (&RequestIDHook{}).BeforeRequest(BeforeRequestContext{}, req)
	if got := out.Header.Get("x-request-id"); got != "web-outer" {
		t.Fatalf("id %q", got)
	}
}
