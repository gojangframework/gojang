package htmxresponse

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBufferedFailureDoesNotCommit(t *testing.T) {
	w := httptest.NewRecorder()
	err := Render(w, 200, func(out http.ResponseWriter) error {
		out.Header().Set("HX-Trigger", "closeModal")
		out.Write([]byte("partial"))
		return errors.New("failed")
	})
	if err == nil || w.Body.Len() != 0 || w.Header().Get("HX-Trigger") != "" {
		t.Fatal("failed render committed response")
	}
}
func TestErrorEscapesAndRetargets(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/", nil)
	r.Header.Set("HX-Request", "true")
	Error(w, r, 500, "<script>alert(1)</script>")
	if w.Code != 500 || w.Header().Get("HX-Retarget") != "#request-errors" || strings.Contains(w.Body.String(), "<script>") || !strings.HasPrefix(w.Result().Header.Get("Content-Type"), "text/html") {
		t.Fatal(w)
	}
}
