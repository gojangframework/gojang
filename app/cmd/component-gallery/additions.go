package main

import "github.com/gojangframework/gojang/app/gojang/views/components"

func addedSections() []section {
	budget := 70.0
	return []section{
		{Name: "Search and form controls", ID: "search-and-form-controls", Examples: []example{
			specimen("Combobox", "combobox", components.ComboboxData{
				Field: components.FieldData{ID: "project-owner", Name: "owner", Label: "Project owner", Help: "Search the team directory.", Options: []components.Option{
					{Label: "Mina Park", Value: "mina"}, {Label: "Sam Rivera", Value: "sam"}, {Label: "Jules Lee", Value: "jules"},
				}},
				EmptyLabel: "Choose a person",
			}),
			specimen("Date picker", "date-picker", components.DatePickerData{
				Field: components.FieldData{ID: "delivery-date", Name: "delivery", Label: "Delivery date", Value: "2027-01-12"},
				Min:   "2027-01-01", Max: "2027-12-31",
			}),
			specimen("Search input", "search-input", components.SearchInputData{
				Field:       components.FieldData{ID: "article-search", Name: "q", Label: "Find an article", Placeholder: "Search titles"},
				SubmitLabel: "Search",
			}),
			specimen("File dropzone", "dropzone", components.FieldData{
				ID: "project-files", Name: "files", Label: "Project files", Help: "Drag images here or choose files.", Accept: "image/*", Multiple: true,
			}),
			specimen("Range slider", "range", components.RangeData{
				Field: components.FieldData{ID: "project-budget", Name: "budget", Label: "Budget threshold"},
				Max:   100, Step: 5, Value: &budget,
			}),
			specimen("Input group", "input-group", components.InputGroupData{
				Field:  components.FieldData{ID: "monthly-cost", Name: "cost", Label: "Monthly cost", Type: "number", Value: "24"},
				Prefix: "$", Suffix: "USD",
			}),
			specimen("Tag input", "tag-input", components.TagInputData{
				Field: components.FieldData{ID: "post-tags", Name: "tags", Label: "Post tags", Value: "go\nhtmx", Placeholder: "Add a topic"}}),
			specimen("Rating", "rating", components.RatingData{
				ID: "post-rating", Name: "rating", Label: "How helpful was this guide?", Options: []components.Option{
					{Label: "1", Value: "1"}, {Label: "2", Value: "2"}, {Label: "3", Value: "3"}, {Label: "4", Value: "4", Selected: true}, {Label: "5", Value: "5"},
				},
			}),
			specimen("OTP input", "otp-input", components.FieldData{
				ID: "verification-code", Name: "code", Label: "Verification code", Help: "Enter the code from your email.", MaxLength: 6,
			}),
		}},
		{Name: "Data and content", ID: "data-and-content", Examples: []example{
			specimen("Empty state", "empty-state", components.EmptyStateData{
				Title: "No drafts yet", Text: "Start a draft to collect your ideas.", Action: &components.LinkData{Text: "See writing tools", URL: "#tag-input"},
			}),
			specimen("Stats", "stats", components.StatsData{
				Label: "Publishing activity", Items: []components.Stat{
					{Label: "Published posts", Value: "128", Detail: "12 this month"},
					{Label: "Subscribers", Value: "2,416", Detail: "84 new this month"},
				},
			}),
			specimen("Description list", "description-list", []components.DescriptionItem{
				{Term: "Owner", Detail: "Mina Park"}, {Term: "Plan", Detail: "Team"}, {Term: "Billing cycle", Detail: "Monthly"},
			}),
			specimen("Timeline", "timeline", components.TimelineData{
				Label: "Order history", Items: []components.TimelineItem{
					{Title: "Order shipped", Text: "Tracking details were emailed.", Time: "Jan 12", DateTime: "2027-01-12"},
					{Title: "Order confirmed", Time: "Jan 10", DateTime: "2027-01-10"},
				},
			}),
			specimen("Carousel", "carousel", components.CarouselData{
				ID: "featured-guides", Label: "Featured guides", Slides: []components.CarouselSlide{
					{Title: "Build your first page", Text: "Add a route and render a Go template."},
					{Title: "Add an HTMX interaction", Text: "Swap in fresh results without leaving the page."},
					{Title: "Publish your changes", Text: "Deploy the app and share it with your team."},
				},
			}),
		}},
		{Name: "Actions and overlays", ID: "actions-and-overlays", Examples: []example{
			specimen("Popover", "popover", components.PopoverData{
				ID: "visibility-settings", Label: "Visibility settings", Title: "Who can see this post?",
				Text:  "Choose a visibility level before publishing.",
				Links: []components.LinkData{{Text: "Review post tags", URL: "#tag-input"}},
			}),
			specimen("Button group", "button-group", components.ButtonGroupData{
				Label: "Draft actions", Buttons: []components.ButtonData{{Text: "Save draft"}, {Text: "Preview", Variant: "secondary"}},
			}),
			specimen("Copy button", "copy-button", components.CopyButtonData{Text: "Copy post reference", Value: "POST-1042"}),
			specimen("Command palette", "command-palette", components.CommandPaletteData{
				ID: "project-commands", OpenLabel: "Open commands", Title: "Project commands", CloseLabel: "Close commands", SearchLabel: "Find a command", Shortcut: true,
				Links: []components.LinkData{{Text: "Jump to stats", URL: "#stats"}, {Text: "View order history", URL: "#timeline"}, {Text: "Find an article", URL: "#search-input"}},
			}),
		}},
	}
}
