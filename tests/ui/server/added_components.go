//go:build uitest

package main

import (
	"bytes"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/gojangframework/gojang/app/gojang/views/components"
	"github.com/gojangframework/gojang/app/gojang/views/renderers"
)

func setupAddedComponentRoutes(router chi.Router, renderer *renderers.Renderer) {
	owner := components.ComboboxData{
		Field: components.FieldData{
			ID: "test-owner", Name: "owner", Label: "Owner", Required: true,
			Options: []components.Option{{Label: "Mina Park", Value: "mina", Selected: true}, {Label: "Sam Rivera", Value: "sam"}},
		},
	}
	router.Get("/test/components/owner", func(w http.ResponseWriter, r *http.Request) {
		if err := renderer.RenderComponent(w, r, "gojang/combobox", owner); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	router.Get("/test/components/additions", func(w http.ResponseWriter, r *http.Request) {
		var page bytes.Buffer
		page.WriteString(`<!doctype html><html lang="en"><head><title>Added components</title>
<link rel="stylesheet" href="/static/components.css">
<script src="/static/vendor/htmx/4.0.2/htmx.min.js" defer></script>
<script src="/static/components.js" defer></script></head><body>
<h1>Added components</h1>
<button type="button" hx-get="/test/components/owner" hx-target="#owner-slot" hx-swap="innerHTML">Replace owner</button>
<form id="added-form"><div id="owner-slot">`)
		value := 6.0
		items := []struct {
			name  string
			data  any
			after string
		}{
			{"combobox", owner, "</div>"},
			{"tag-input", components.TagInputData{Field: components.FieldData{ID: "test-tags", Name: "tags", Label: "Tags", Value: "go", Required: true}}, ""},
			{"range", components.RangeData{Field: components.FieldData{ID: "test-range", Name: "count", Label: "Count"}, Max: 10, Value: &value}, ""},
			{"dropzone", components.FieldData{ID: "test-files", Name: "files", Label: "Files", Accept: ".txt", Multiple: true}, ""},
			{"date-picker", components.DatePickerData{Field: components.FieldData{ID: "test-date", Name: "date", Label: "Date"}, Min: "2027-01-01"}, ""},
			{"otp-input", components.FieldData{ID: "test-code", Name: "code", Label: "Code", MaxLength: 6}, ""},
			{"rating", components.RatingData{ID: "test-rating", Name: "rating", Label: "Rating", Options: []components.Option{{Label: "One", Value: "1"}, {Label: "Two", Value: "2"}}}, `<button type="reset">Reset</button></form>`},
			{"copy-button", components.CopyButtonData{Text: "Copy reference", Value: "POST-1042"}, ""},
			{"popover", components.PopoverData{ID: "test-popover", Label: "Show details", Text: "Popover content"}, ""},
			{"carousel", components.CarouselData{ID: "test-carousel", Label: "Guides", Slides: []components.CarouselSlide{{Title: "First guide"}, {Title: "Second guide"}}}, ""},
			{"command-palette", components.CommandPaletteData{ID: "test-palette", Title: "Commands", OpenLabel: "Open commands", CloseLabel: "Close", SearchLabel: "Find action", Shortcut: true, Links: []components.LinkData{{Text: "First guide", URL: "#first"}, {Text: "Second guide", URL: "#second"}}}, ""},
		}
		for _, item := range items {
			if err := renderer.RenderComponent(&bufferWriter{Buffer: &page}, r, "gojang/"+item.name, item.data); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			page.WriteString(item.after)
		}
		page.WriteString("</body></html>")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page.Bytes())
	})
}
