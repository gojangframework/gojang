// Package components defines data for the public Go template components.
package components

type ButtonData struct {
	ID, Text, Type, Variant, Name, Value, OpenDialog string
	Disabled                                         bool
}

type LinkData struct {
	Text, URL string
	Current   bool
}

type Option struct {
	Label, Value       string
	Selected, Disabled bool
}

// FieldData is shared by native form controls. Leave Value empty for passwords
// and file inputs. Help and Error are linked to the control through its ID.
type FieldData struct {
	ID, Name, Label, Type, Value, Help, Error        string
	Autocomplete, Placeholder, Accept                string
	Required, Disabled, Checked, Autofocus, Multiple bool
	MaxLength, Rows                                  int
	Options                                          []Option
}

type LabelData struct {
	For, Text string
}

type LinksData struct {
	Label string
	Links []LinkData
}

type NavbarData struct {
	Label string
	Brand LinkData
	Links []LinkData
}

type FooterData struct {
	Text       string
	Navigation LinksData
}

type CardData struct {
	Title, Text string
	Link        *LinkData
}

type BadgeData struct {
	Text, Variant string
}

type AvatarData struct {
	Name, Initials, ImageURL string
}

type DisclosureData struct {
	ID, Label, Text string
	Open            bool
}

type DropdownData struct {
	Label string
	Menu  LinksData
}

type AccordionData struct {
	ID    string
	Items []DisclosureData
}

type TabsData struct {
	ID, Label string
	Items     []Tab
}

type Tab struct {
	Label, Text string
}

// ModalData uses an in-page Text body or a ContentID for a separate fragment
// target. CloseLabel also provides the accessible name for the close button.
type ModalData struct {
	ID, Title, Text, CloseLabel, ContentID, FocusFallback string
	ManagedEditor                                         bool
}

type ModalHeadingData struct {
	ID, Title, CloseLabel string
}

type DrawerData struct {
	ID, Title, CloseLabel string
	Navigation            LinksData
}

type NoticeData struct {
	Text, Variant string
}

type ToastData struct {
	Text, Variant, DismissLabel string
}

type LoadingData struct {
	ID, Text string
}

type ProgressData struct {
	ID, Label string
	Max       float64
	// A nil Value renders indeterminate progress.
	Value *float64
}

type TooltipData struct {
	ID, Label, Text string
}

type Step struct {
	Label   string
	Current bool
}

type StepsData struct {
	Label string
	Items []Step
}

type FieldsetData struct {
	Legend             string
	Checkboxes, Radios []FieldData
}

type PagerData struct {
	Label, PrevURL, NextURL, PrevLabel, NextLabel, Summary string
}

type TableRow struct {
	Cells []any
}

type TableData struct {
	Caption, EmptyMessage string
	Columns               []string
	Rows                  []TableRow
	Pagination            *PagerData
}
