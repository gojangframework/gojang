package views

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestComponentAssetRoutes(t *testing.T) {
	handler, err := NewComponentAssets()
	if err != nil {
		t.Fatal(err)
	}
	for _, check := range []struct {
		url, contentType, text string
	}{
		{"/static/components.css", "text/css", ".gj-button"},
		{"/static/components.js", "text/javascript", "data-gojang-overlay"},
	} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, check.url, nil))
		if recorder.Code != http.StatusOK || !strings.HasPrefix(recorder.Header().Get("Content-Type"), check.contentType) ||
			!strings.Contains(recorder.Body.String(), check.text) {
			t.Fatalf("missing asset or wrong media type at %s", check.url)
		}
		head := httptest.NewRecorder()
		handler.ServeHTTP(head, httptest.NewRequest(http.MethodHead, check.url, nil))
		if head.Code != http.StatusOK || head.Body.Len() != 0 {
			t.Fatalf("HEAD did not serve headers only at %s", check.url)
		}
	}
	for _, url := range []string{"/static/components/button/component.html", "/views/templates/components/button/component.html"} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, url, nil))
		if recorder.Code != http.StatusNotFound {
			t.Fatalf("component source was served from %s", url)
		}
	}
}
