//go:build uitest

package main

import (
	"bytes"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/gojangframework/gojang/app/gojang/views/components"
	"github.com/gojangframework/gojang/app/gojang/views/renderers"
)

func setupComponentRoutes(router chi.Router, renderer *renderers.Renderer) {
	renderTabs := func(w http.ResponseWriter, r *http.Request, id string) error {
		return renderer.RenderComponent(w, r, "gojang/tabs", components.TabsData{
			ID: id, Label: "Profile tabs", Items: []components.Tab{
				{Label: "Details", Text: "Profile information"},
				{Label: "Activity", Text: "Recent activity"},
			},
		})
	}
	router.Get("/test/components/tabs", func(w http.ResponseWriter, r *http.Request) {
		if err := renderTabs(w, r, "first"); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	router.Get("/test/components", func(w http.ResponseWriter, r *http.Request) {
		var page bytes.Buffer
		page.WriteString(`<!doctype html><html lang="en"><head><title>Components test</title>
<meta name="viewport" content="width=device-width, initial-scale=1">
<link rel="stylesheet" href="/static/components.css">
<script src="/static/vendor/htmx/4.0.2/htmx.min.js"></script>
<script src="/static/components.js" defer></script></head><body>
<h1>Components</h1>
<button type="button" hx-get="/test/components/tabs" hx-target="#first-tabs" hx-swap="innerHTML"
    hx-indicator="#wait" hx-disable="this">Refresh first tabs</button>`)
		items := []struct {
			name string
			data any
		}{
			{"loading", components.LoadingData{ID: "wait", Text: "Loading"}},
			{"button", components.ButtonData{Text: "Open drawer", OpenDialog: "nav-drawer"}},
			{"drawer-sidebar", components.DrawerData{ID: "nav-drawer", Title: "Navigation", CloseLabel: "Close"}},
			{"toast", components.ToastData{Text: "Message", Variant: "success", DismissLabel: "Dismiss"}},
		}
		for _, item := range items {
			if err := renderer.RenderComponent(&bufferWriter{Buffer: &page}, r, "gojang/"+item.name, item.data); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		for _, id := range []string{"first", "second"} {
			fmt.Fprintf(&page, `<section id="%s-tabs">`, id)
			if err := renderTabs(&bufferWriter{Buffer: &page}, r, id); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			page.WriteString("</section>")
		}
		page.WriteString("</body></html>")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page.Bytes())
	})
}

type bufferWriter struct{ *bytes.Buffer }

func (w *bufferWriter) Header() http.Header { return make(http.Header) }
func (w *bufferWriter) WriteHeader(int)     {}
