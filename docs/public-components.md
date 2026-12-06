# Public site components

[Browse the live gallery and individual API pages](https://gojangframework.github.io/components/) on the documentation site.

Gojang’s public components are named Go templates with plain CSS. They render in full pages and in HTMX fragments. Use the component data types in `app/gojang/views/components` when mapping handler data into a view.

```go
import "github.com/gojangframework/gojang/app/gojang/views/components"

// Inside a handler.
renderer.Render(w, r, "example.html", &renderers.TemplateData{
    Data: map[string]interface{}{
        "SaveButton": components.ButtonData{Type: "submit", Text: "Save"},
    },
})
```

```html
{{template "gojang/button" .Data.SaveButton}}
```

Use `Render` for a page, `RenderPartial` for a fragment that composes multiple pieces, and `RenderComponent` for a direct response such as a toast. Give every interactive instance a stable ID and pass translated labels and messages from the feature. Keep the ID unchanged across swaps of the same instance.

## Component reference

Each example expects the corresponding value in `TemplateData.Data`. `FieldData` accepts an ID, form name, label, help text, error, and the native control’s state. Set `Required` and `Disabled` where the control supports them. Components connect help text and errors to their controls using `aria-describedby`.

| Component | Template call | Go data | Inputs and behavior |
|---|---|---|---|
| Accordion | `{{template "gojang/accordion" .Data.Accordion}}` | `AccordionData` | Native disclosures. A stable group ID keeps one item open. Enter and Space toggle the summary. |
| Alert | `{{template "gojang/alert" .Data.Alert}}` | `NoticeData` | Set the message and an optional success, warning, error, or info variant. Errors use an alert role. |
| Avatar | `{{template "gojang/avatar" .Data.Avatar}}` | `AvatarData` | Supply the accessible name, optional image URL, and fallback initials. |
| Badge | `{{template "gojang/badge" .Data.Badge}}` | `BadgeData` | Short text with info, success, warning, error, or neutral styling. |
| Breadcrumbs | `{{template "gojang/breadcrumbs" .Data.Breadcrumbs}}` | `LinksData` | List ancestors with URLs and mark the current item with Current. |
| Button | `{{template "gojang/button" .Data.Button}}` | `ButtonData` | Defaults to type button. Supports submit, disabled, secondary and danger variants, and an OpenDialog ID. |
| Card | `{{template "gojang/card" .Data.Card}}` | `CardData` | A title, body text, and optional link. Use the start and end templates for feature markup. |
| Checkbox | `{{template "gojang/checkbox" .Data.Checkbox}}` | `FieldData` | Uses Checked for initial state. Give each item a unique ID and use a common Name for multi-select values. |
| Divider | `{{template "gojang/divider" .}}` | — | A semantic horizontal rule. |
| Drawer Sidebar | `{{template "gojang/drawer-sidebar" .Data.DrawerSidebar}}` | `DrawerData` | Supply ID, Title, CloseLabel, and Navigation. Open with a Button whose OpenDialog matches. Escape closes and returns focus. |
| Dropdown | `{{template "gojang/dropdown" .Data.Dropdown}}` | `DropdownData` | A native summary opens a list of links. Escape closes it and focuses the summary. |
| Fieldset | `{{template "gojang/fieldset" .Data.Fieldset}}` | `FieldsetData` | Set Legend and Checkbox or Radio items through Checkboxes and Radios. Use start and end templates for a custom group. |
| File Input | `{{template "gojang/file-input" .Data.FileInput}}` | `FieldData` | Supports Accept, Multiple, and inline errors. Submit in a multipart form. |
| Footer | `{{template "gojang/footer" .Data.Footer}}` | `FooterData` | Optional text and a labelled set of links. |
| Hero | `{{template "gojang/hero" .Data.Hero}}` | `CardData` | A page heading, introduction, and optional primary link. |
| Label | `{{template "gojang/label" .Data.Label}}` | `LabelData` | For matches the ID of the associated form control. |
| Link | `{{template "gojang/link" .Data.Link}}` | `LinkData` | Set URL and Text. Current marks the current page. |
| List | `{{template "gojang/list" .Data.List}}` | `[]LinkData` | Outputs links or plain text when URL is empty. Start and end templates support custom items. |
| Loading | `{{template "gojang/loading" .Data.Loading}}` | `LoadingData` | Pass ID and Text. Target the ID with hx-indicator to reveal it during requests. |
| Menu | `{{template "gojang/menu" .Data.Menu}}` | `LinksData` | A list of ordinary links using standard Tab navigation. Start and end templates support custom items. |
| Modal | `{{template "gojang/modal" .Data.Modal}}` | `ModalData` | Supply ID, Title, CloseLabel, and Text for a static dialog, or ContentID for a fragment target. Escape closes and returns focus. |
| Navbar | `{{template "gojang/navbar" .Data.Navbar}}` | `NavbarData` | A brand link and a labelled group of site links that wrap at narrow widths. |
| Pagination | `{{template "gojang/pagination" .Data.Pagination}}` | `PagerData` | Supply PrevURL, NextURL, and Summary, plus optional labels. An empty URL disables that direction. |
| Progress | `{{template "gojang/progress" .Data.Progress}}` | `ProgressData` | Label the progress element. Use Max and a Value pointer for determinate progress. A nil Value shows an indeterminate state. |
| Radio | `{{template "gojang/radio" .Data.Radio}}` | `FieldData` | Give each option its own ID and the same Name. Checked sets the initial selection. |
| Select | `{{template "gojang/select" .Data.Select}}` | `FieldData` | Provide Options with Label and Value. For multiple selection, set Multiple and mark each selected option. |
| Skeleton | `{{template "gojang/skeleton" .}}` | — | A visual placeholder. Announce loading on the surrounding results region. |
| Steps | `{{template "gojang/steps" .Data.Steps}}` | `StepsData` | An ordered list with the active item marked Current. |
| Table | `{{template "gojang/table" .Data.Table}}` | `TableData` | Caption, column labels, rows, and optional pagination. Set EmptyMessage for zero rows. |
| Tabs | `{{template "gojang/tabs" .Data.Tabs}}` | `TabsData` | Pass an ID and ordered items. Arrow keys, Home, and End move focus. Enter or Space activates the focused tab. |
| Text Input | `{{template "gojang/text-input" .Data.TextInput}}` | `FieldData` | Set Type, optional autocomplete and placeholder, and a maximum length. Passwords render without a value. |
| Textarea | `{{template "gojang/textarea" .Data.Textarea}}` | `FieldData` | Supports Rows, MaxLength, placeholder, and retained text. |
| Toast | `{{template "gojang/toast" .Data.Toast}}` | `ToastData` | Supply the message, variant, and dismiss label. The toast stays visible until dismissed. |
| Toggle | `{{template "gojang/toggle" .Data.Toggle}}` | `FieldData` | A labelled switch backed by a checkbox. Use Checked and Value for form submission. |
| Tooltip | `{{template "gojang/tooltip" .Data.Tooltip}}` | `TooltipData` | A focusable trigger and short help text. Hover or focus reveals it. Escape dismisses it. |

## Server validation

Give the form a native action and method, preserve the hidden CSRF token, and add explicitly targeted HTMX attributes where the flow supports an in-place update.

```html
<form action="/contact" method="post" hx-post="/contact" hx-target="#contact-region"
    hx-swap="innerHTML" hx-sync="this:drop" hx-disable="find button[type=submit]">
    <input type="hidden" name="csrf_token" value="{{.CSRFToken}}">
    {{template "gojang/text-input" .Data.Email}}
    {{template "gojang/textarea" .Data.Message}}
    {{template "gojang/alert" .Data.FormError}}
    {{template "gojang/button" .Data.Submit}}
</form>
```

Pass field errors and non-sensitive submitted values back into `components.FieldData`. For an HTMX validation failure, Gojang can render the same form into the target with HTTP 422 using `htmxresponse.Render`. The public sign-in form uses the existing auth status and redirect behavior and preserves email and the requested destination on an unsuccessful submission.

## Filterable and paginated results

Keep the form outside the region it updates. The handler reads the query and page from the request, renders the full page for native navigation, and returns the region including its wrapper for the targeted swap. Include active filters in both pager URLs.

```html
<form action="/directory" method="get" hx-get="/directory" hx-target="#directory-results"
    hx-swap="outerHTML" hx-sync="#directory-results:replace" hx-push-url="true"
    hx-indicator="#directory-loading">
    {{template "gojang/text-input" .Data.Query}}
    {{template "gojang/button" .Data.Search}}
</form>
{{template "gojang/loading" .Data.Loading}}
```

The fragment template keeps the target ID stable. The pager renders normal links with the same URL that the enhanced navigation requests.

```html
<section id="directory-results" aria-label="{{.Data.ResultsLabel}}">
    {{template "gojang/table" .Data.Table}}
    <div hx-boost:inherited="target:#directory-results swap:outerHTML">
        {{template "gojang/pagination" .Data.Pager}}
    </div>
</section>
```

Pass pagination to either the table or the standalone wrapper in this example. The standalone wrapper gives the caller control over the request target and swap. Existing `table`, `renderers.TableData`, and `renderers.PaginationData` calls still work.

## Dialog with an HTMX-loaded form

For a text dialog, pass a `components.ModalData` value with `Text` and set the opener’s `ButtonData.OpenDialog` to its ID. For a remote dialog, give the modal a stable `ContentID` and point the opener at that ID.

```html
<button type="button" class="gj-button" hx-get="/posts/new" hx-target="#post-editor-body"
    hx-swap="innerHTML" hx-sync="#post-editor-body:replace">New post</button>
{{template "gojang/modal" .Data.Editor}}
```

Render the named `gojang/modal/header` template with `ModalHeadingData`, followed by the feature form in its fragment. Use a distinct heading ID and provide a close label. Use `data-gojang-close` on other dismissal buttons. Keep the fragment inside the existing dialog on HTTP 422. On success, return a `<hx-partial>` that clears the content region and another if the results also need to change. The public posts templates show the built-in editor integration.

## Add or customize a component

Keep each component in its own directory under `app/views/templates/components/`. Put named Go templates in `component.html`, scoped plain CSS in `component.css`, and browser behavior in `component.js` where needed. Public layouts load both same-origin bundles once. Keep JavaScript self-contained so each file can run in the shared script bundle. The CSS variables in `shared.css` define the public component palette, borders, and radius.

Feature-specific template definitions can live in `app/<feature>/templates/components/`, where only that feature’s full pages and partials can use them. Keep visual state in browser code and request state in HTMX attributes or server-rendered fragments.

See [HTMX Integration Patterns](./htmx-patterns.md) and the [Rendering Primitives Guide](./rendering-primitives-guide.md) for renderer choices, CSRF, and response behavior.
