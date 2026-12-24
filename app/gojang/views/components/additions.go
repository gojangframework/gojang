package components

// ComboboxData uses Field.Options as the source of labels and submitted values.
// At most one option should be marked Selected.
type ComboboxData struct {
	Field                                    FieldData
	EmptyLabel, NoResults, SelectionRequired string
}

type DatePickerData struct {
	Field FieldData
	// Dates use YYYY-MM-DD, including Field.Value.
	Min, Max string
}

type EmptyStateData struct {
	Title, Text string
	Action      *LinkData
}

type Stat struct {
	Label, Value, Detail string
}

type StatsData struct {
	Label string
	Items []Stat
}

type PopoverData struct {
	ID, Label, Title, Text string
	Links                  []LinkData
}

type SearchInputData struct {
	Field       FieldData
	SubmitLabel string
}

type RangeData struct {
	Field          FieldData
	Min, Max, Step float64
	// Nil uses the browser's default value.
	Value *float64
}

type InputGroupData struct {
	Field          FieldData
	Prefix, Suffix string
}

type DescriptionItem struct {
	Term, Detail string
}

type TimelineItem struct {
	Title, Text, Time, DateTime string
}

type TimelineData struct {
	Label string
	Items []TimelineItem
}

// TagInputData uses one newline-delimited form value in Field.Value.
type TagInputData struct {
	Field                 FieldData
	AddLabel, RemoveLabel string
}

type ButtonGroupData struct {
	Label   string
	Buttons []ButtonData
}

// RatingData renders radio options with caller-supplied accessible labels.
type RatingData struct {
	ID, Name, Label    string
	Options            []Option
	Required, Disabled bool
}

type CopyButtonData struct {
	Text, Value, SuccessText, ErrorText string
}

type CarouselSlide struct {
	ImageURL, ImageAlt, Title, Text string
}

type CarouselData struct {
	ID, Label, PrevLabel, NextLabel string
	Slides                          []CarouselSlide
}

type CommandPaletteData struct {
	ID, OpenLabel, Title, CloseLabel, SearchLabel, NoResults string
	Links                                                    []LinkData
	// Shortcut opts into Ctrl+K or Command+K. Enable it on one palette per page.
	Shortcut bool
}
