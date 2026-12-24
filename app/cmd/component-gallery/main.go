// Command component-gallery exports interactive examples for the documentation site.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"

	"github.com/gojangframework/gojang/app/gojang/views"
	"github.com/gojangframework/gojang/app/gojang/views/components"
	"github.com/gojangframework/gojang/app/gojang/views/renderers"
)

type part struct {
	component string
	data      any
}

type example struct {
	Name  string `json:"name"`
	ID    string `json:"id"`
	HTML  string `json:"html"`
	parts []part
}

type section struct {
	Name     string    `json:"name"`
	ID       string    `json:"id"`
	Examples []example `json:"examples"`
}

func specimen(name, id string, data any) example {
	return example{Name: name, ID: id, parts: []part{{id, data}}}
}

func gallery() []section {
	posts := components.LinkData{Text: "Posts", URL: "#table"}
	home := components.LinkData{Text: "Home", URL: "#page-layout"}
	profile := components.LinkData{Text: "Profile", URL: "#avatar"}
	guide := components.LinkData{Text: "Read the guide", URL: "/docs/public-components"}
	links := components.LinksData{Label: "Example navigation", Links: []components.LinkData{posts, profile}}
	progress := 65.0
	radio := []components.FieldData{
		{ID: "public-visibility", Name: "visibility", Label: "Public", Value: "public", Checked: true},
		{ID: "private-visibility", Name: "visibility", Label: "Private", Value: "private"},
	}
	return []section{
		{Name: "Actions and forms", ID: "actions-and-forms", Examples: []example{
			{Name: "Button", ID: "button", parts: []part{
				{"button", components.ButtonData{Text: "Save"}},
				{"button", components.ButtonData{Text: "Cancel", Variant: "secondary"}},
				{"button", components.ButtonData{Text: "Pending", Disabled: true}},
			}},
			specimen("Link", "link", guide),
			{Name: "Label", ID: "label", parts: []part{
				{"label", components.LabelData{For: "display-name", Text: "Display name"}},
				{"text-input", components.FieldData{ID: "display-name", Name: "name", Value: "Mina Park", Help: "Shown beside your posts."}},
			}},
			specimen("Text input", "text-input", components.FieldData{ID: "email", Name: "email", Label: "Email", Type: "email", Value: "mina@", Error: "Enter a complete email address."}),
			specimen("Textarea", "textarea", components.FieldData{ID: "comment", Name: "comment", Label: "Comment", Placeholder: "Write a comment", Rows: 2}),
			specimen("Select", "select", components.FieldData{ID: "sort", Name: "sort", Label: "Sort by", Options: []components.Option{
				{Label: "Newest first", Value: "new"}, {Label: "Oldest first", Value: "old"},
			}}),
			specimen("Checkbox", "checkbox", components.FieldData{ID: "digest", Name: "digest", Label: "Send me a weekly digest", Checked: true}),
			{Name: "Radio", ID: "radio", parts: []part{{"radio", radio[0]}, {"radio", radio[1]}}},
			specimen("File input", "file-input", components.FieldData{ID: "photo", Name: "photo", Label: "Profile photo", Accept: "image/*"}),
			specimen("Fieldset", "fieldset", components.FieldsetData{Legend: "Notifications", Checkboxes: []components.FieldData{
				{ID: "replies", Name: "replies", Label: "Replies", Checked: true}, {ID: "updates", Name: "updates", Label: "Product updates"},
			}}),
			specimen("Toggle", "toggle", components.FieldData{ID: "email-updates", Name: "email_updates", Label: "Email updates", Checked: true}),
		}},
		{Name: "Content and layout", ID: "page-layout", Examples: []example{
			specimen("Navbar", "navbar", components.NavbarData{Label: "Example navigation", Brand: components.LinkData{Text: "Gojang", URL: "#page-layout"}, Links: links.Links}),
			specimen("Footer", "footer", components.FooterData{Text: "© Gojang", Navigation: links}),
			specimen("Hero", "hero", components.CardData{Title: "Field notes", Text: "Share what you’re learning.", Link: &posts}),
			specimen("Card", "card", components.CardData{Title: "Getting started", Text: "Build your first public page.", Link: &guide}),
			{Name: "Badge", ID: "badge", parts: []part{
				{"badge", components.BadgeData{Text: "Guide"}}, {"badge", components.BadgeData{Text: "Published", Variant: "success"}},
				{"badge", components.BadgeData{Text: "Draft", Variant: "neutral"}},
			}},
			specimen("Avatar", "avatar", components.AvatarData{Name: "Mina Park", Initials: "MP"}),
			specimen("List", "list", []components.LinkData{posts, profile, guide}),
			specimen("Table", "table", components.TableData{Caption: "Recent posts", Columns: []string{"Title", "Status"}, Rows: []components.TableRow{
				{Cells: []any{"Field notes", "Published"}}, {Cells: []any{"Writing tips", "Draft"}},
			}}),
			{Name: "Divider", ID: "divider", parts: []part{{"label", components.LabelData{Text: "Account"}}, {"divider", nil}, {"label", components.LabelData{Text: "Preferences"}}}},
		}},
		{Name: "Navigation and overlays", ID: "navigation-and-overlays", Examples: []example{
			specimen("Pagination", "pagination", components.PagerData{Summary: "Page 1 of 3", NextURL: "#table"}),
			specimen("Breadcrumbs", "breadcrumbs", components.LinksData{Label: "Example breadcrumbs", Links: []components.LinkData{home, posts, {Text: "Edit", Current: true}}}),
			specimen("Menu", "menu", links),
			specimen("Dropdown", "dropdown", components.DropdownData{Label: "Account", Menu: links}),
			specimen("Accordion", "accordion", components.AccordionData{ID: "faq", Items: []components.DisclosureData{
				{Label: "Can I edit a post?", Text: "Open a post you own and choose Edit."},
				{Label: "Where are my drafts?", Text: "Filter the posts list by Draft."},
			}}),
			specimen("Tabs", "tabs", components.TabsData{ID: "account-tabs", Label: "Account", Items: []components.Tab{
				{Label: "Details", Text: "Manage your account details."}, {Label: "Activity", Text: "No recent activity."},
			}}),
			{Name: "Modal", ID: "modal", parts: []part{
				{"button", components.ButtonData{Text: "Show confirmation", Variant: "secondary", OpenDialog: "gallery-modal"}},
				{"modal", components.ModalData{ID: "gallery-modal", Title: "Discard draft?", Text: "Any unsaved changes will be lost.", CloseLabel: "Close"}},
			}},
			{Name: "Drawer sidebar", ID: "drawer-sidebar", parts: []part{
				{"button", components.ButtonData{Text: "Open navigation", Variant: "secondary", OpenDialog: "gallery-drawer"}},
				{"drawer-sidebar", components.DrawerData{ID: "gallery-drawer", Title: "Navigation", CloseLabel: "Close", Navigation: links}},
			}},
		}},
		{Name: "Feedback", ID: "feedback", Examples: []example{
			{Name: "Alert", ID: "alert", parts: []part{
				{"alert", components.NoticeData{Text: "Success · Post published.", Variant: "success"}},
				{"alert", components.NoticeData{Text: "Error · Review the title and try again.", Variant: "error"}},
			}},
			specimen("Loading", "loading", components.LoadingData{ID: "pending-request", Text: "Loading posts"}),
			specimen("Skeleton", "skeleton", nil),
			specimen("Progress", "progress", components.ProgressData{ID: "upload-progress", Label: "Upload · 65%", Max: 100, Value: &progress}),
			{Name: "Toast", ID: "toast", parts: []part{
				{"button", components.ButtonData{ID: "show-gallery-toast", Text: "Show toast", Variant: "secondary"}},
				{"toast", components.ToastData{Text: "Post saved", Variant: "success", DismissLabel: "Dismiss"}},
			}},
			specimen("Tooltip", "tooltip", components.TooltipData{ID: "public-tip", Label: "Public visibility", Text: "Anyone with the link can read this post."}),
			specimen("Steps", "steps", components.StepsData{Label: "Publishing steps", Items: []components.Step{
				{Label: "Draft"}, {Label: "Review", Current: true}, {Label: "Publish"},
			}}),
		}},
	}
}

func main() {
	out := flag.String("out", "../page/static/component-gallery", "directory for the documentation snapshot")
	flag.Parse()
	if err := export(*out); err != nil {
		log.Fatal(err)
	}
}

func export(out string) error {
	renderer, err := renderers.NewRenderer(false)
	if err != nil {
		return err
	}
	assets, err := views.NewComponentAssets()
	if err != nil {
		return err
	}
	sections := append(gallery(), addedSections()...)
	request := httptest.NewRequest(http.MethodGet, "/components", nil)
	for _, group := range sections {
		for i := range group.Examples {
			item := &group.Examples[i]
			var html bytes.Buffer
			for _, part := range item.parts {
				recorder := httptest.NewRecorder()
				if err := renderer.RenderComponent(recorder, request, "gojang/"+part.component, part.data); err != nil {
					return fmt.Errorf("render %s: %w", item.ID, err)
				}
				if part.component == "toast" {
					html.WriteString("<template data-gallery-toast>")
				}
				html.Write(bytes.TrimSpace(recorder.Body.Bytes()))
				if part.component == "toast" {
					html.WriteString("</template>")
				}
			}
			item.HTML = html.String()
		}
	}

	examples, err := json.MarshalIndent(sections, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, "examples.json"), append(examples, '\n'), 0o644); err != nil {
		return err
	}
	for _, file := range []string{"components.css", "components.js"} {
		recorder := httptest.NewRecorder()
		assets.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/static/"+file, nil))
		if recorder.Code != http.StatusOK {
			return fmt.Errorf("read %s: HTTP %d", file, recorder.Code)
		}
		if err := os.WriteFile(filepath.Join(out, file), recorder.Body.Bytes(), 0o644); err != nil {
			return err
		}
	}
	return nil
}
