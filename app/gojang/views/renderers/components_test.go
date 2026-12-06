package renderers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gojangframework/gojang/app/gojang/views/components"
)

func TestPublicComponents(t *testing.T) {
	renderer, err := NewRenderer(false)
	if err != nil {
		t.Fatal(err)
	}
	link := components.LinkData{Text: "Posts", URL: "/posts"}
	links := components.LinksData{Label: "Site", Links: []components.LinkData{link}}
	field := components.FieldData{
		ID: "example", Name: "example", Label: "Example", Value: "<script>",
		Help: "Help", Error: "Try again",
	}
	value := 0.0
	cases := []struct {
		name string
		data any
		want string
	}{
		{"accordion", components.AccordionData{ID: "faq", Items: []components.DisclosureData{{Label: "Question"}}}, `name="faq"`},
		{"alert", components.NoticeData{Text: "Problem", Variant: "error"}, `role="alert"`},
		{"avatar", components.AvatarData{Name: "Mina Park", Initials: "MP"}, `aria-label="Mina Park"`},
		{"badge", components.BadgeData{Text: "New"}, "New"},
		{"breadcrumbs", links, "<ol"},
		{"button", components.ButtonData{Text: "Save"}, `type="button"`},
		{"card", components.CardData{Title: "Example"}, "<article"},
		{"checkbox", field, `type="checkbox"`},
		{"divider", nil, "<hr"},
		{"drawer-sidebar", components.DrawerData{ID: "drawer", Title: "Navigation", Navigation: links}, "<dialog"},
		{"dropdown", components.DropdownData{Label: "Account", Menu: links}, "<summary"},
		{"fieldset", components.FieldsetData{Legend: "Group", Checkboxes: []components.FieldData{field}}, "<legend>Group"},
		{"file-input", field, `type="file"`},
		{"footer", components.FooterData{Text: "Gojang", Navigation: links}, "<footer"},
		{"hero", components.CardData{Title: "Public site", Link: &link}, "<h1>Public site"},
		{"label", components.LabelData{For: "example", Text: "Example"}, `for="example"`},
		{"link", link, `href="/posts"`},
		{"list", links.Links, "<li>"},
		{"loading", components.LoadingData{ID: "loading", Text: "Loading"}, `role="status"`},
		{"menu", links, "<ul"},
		{"modal", components.ModalData{ID: "dialog", Title: "Confirmation", CloseLabel: "Close"}, `aria-labelledby="dialog-title"`},
		{"navbar", components.NavbarData{Label: "Site", Brand: link, Links: links.Links}, "<nav"},
		{"pagination", components.PagerData{NextURL: "?page=2&status=draft"}, `href="?page=2&amp;status=draft"`},
		{"progress", components.ProgressData{ID: "progress", Label: "Uploading", Max: 100, Value: &value}, `value="0"`},
		{"radio", field, `type="radio"`},
		{"select", components.FieldData{ID: "choice", Name: "choice", Value: "one", Options: []components.Option{{Value: "one", Label: "One"}}}, `value="one" selected`},
		{"skeleton", nil, `aria-hidden="true"`},
		{"steps", components.StepsData{Label: "Sign up", Items: []components.Step{{Label: "Details", Current: true}}}, `aria-current="step"`},
		{"table", components.TableData{Caption: "Posts", Columns: []string{"Title"}}, "<caption>Posts"},
		{"tabs", components.TabsData{ID: "account", Items: []components.Tab{{Label: "Profile", Text: "Information"}}}, `href="#account-panel-0"`},
		{"text-input", field, `value="&lt;script&gt;"`},
		{"textarea", field, "&lt;script&gt;"},
		{"toast", components.ToastData{Text: "Saved", DismissLabel: "Dismiss"}, "data-gojang-dismiss-toast"},
		{"toggle", field, `role="switch"`},
		{"tooltip", components.TooltipData{ID: "information", Label: "Info", Text: "More info"}, `aria-describedby="information"`},
	}
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			err := renderer.RenderComponent(recorder, request, "gojang/"+test.name, test.data)
			if err != nil {
				t.Fatal(err)
			}
			if body := recorder.Body.String(); !strings.Contains(body, test.want) {
				t.Fatalf("component missing %q: %s", test.want, body)
			}
		})
	}
}

func TestPublicPilotRendersPageAndFragment(t *testing.T) {
	renderer, err := NewRenderer(false)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, "/posts", nil)
	full := httptest.NewRecorder()
	if err := renderer.Render(full, request, "posts/index.html", nil); err != nil {
		t.Fatal(err)
	}
	fragment := httptest.NewRecorder()
	if err := renderer.RenderPartial(fragment, request, "posts/list", nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(full.Body.String(), strings.TrimSpace(fragment.Body.String())) {
		t.Fatal("the posts page and partial did not render the same list")
	}
	for _, asset := range []string{"/static/components.css", "/static/components.js"} {
		if strings.Count(full.Body.String(), asset) != 1 || strings.Contains(fragment.Body.String(), asset) {
			t.Fatalf("expected %s only in the public layout", asset)
		}
	}
}
