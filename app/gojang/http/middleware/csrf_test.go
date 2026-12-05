package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCSRFRejectsHTMXMutationAsHTML(t *testing.T) {
	called := false
	handler := CSRF(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))
	req := httptest.NewRequest("DELETE", "http://example.com/posts/1", nil)
	req.Header.Set("HX-Request", "true")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if called || w.Code != 403 || w.Header().Get("HX-Retarget") != "#request-errors" {
		t.Fatal("CSRF protection or fragment response failed")
	}
}
