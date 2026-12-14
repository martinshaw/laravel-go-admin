package tables

import (
	"go.laravel.com/str"
	"go.laravel.com/web"
)

// Builtin action names rendered specially by the admin UI.
const (
	BuiltinEdit   = "edit"
	BuiltinDelete = "delete"
)

// ActionFunc runs a custom row action against a loaded record.
// The returned value is JSON-encoded to the client (use nil for 204).
type ActionFunc func(ctx ActionContext) (any, error)

// AuthorizeFunc optionally gates a custom action. Nil means “use Update policy”.
type AuthorizeFunc func(r *web.Request, record any) error

// ActionContext is passed to custom action handlers.
type ActionContext struct {
	Request *web.Request
	Record  any
}

// Action is a table row action (Filament-style). Built-ins use Builtin; custom
// actions set Run. Handlers are never serialized to the SPA.
type Action struct {
	Name      string `json:"name"`
	Label     string `json:"label"`
	Icon      string `json:"icon,omitempty"`
	Color     string `json:"color,omitempty"` // Blueprint intent: primary, success, warning, danger
	Confirm   string `json:"confirm,omitempty"`
	Builtin   string `json:"builtin,omitempty"` // edit | delete
	run       ActionFunc
	authorize AuthorizeFunc
}

// EditAction is the default navigate-to-edit row action.
func EditAction() Action {
	return Action{
		Name:    BuiltinEdit,
		Label:   "Edit",
		Icon:    "edit",
		Builtin: BuiltinEdit,
	}
}

// DeleteAction is the default delete row action (UI confirms, then DELETE).
func DeleteAction() Action {
	return Action{
		Name:    BuiltinDelete,
		Label:   "Delete",
		Icon:    "trash",
		Color:   "danger",
		Confirm: "Delete this record?",
		Builtin: BuiltinDelete,
	}
}

// NewAction starts a custom row action.
func NewAction(name string) Action {
	label := str.Headline(name)
	return Action{Name: name, Label: label}
}

func (a Action) WithLabel(v string) Action {
	a.Label = v
	return a
}

func (a Action) WithIcon(v string) Action {
	a.Icon = v
	return a
}

func (a Action) WithColor(v string) Action {
	a.Color = v
	return a
}

func (a Action) WithConfirm(v string) Action {
	a.Confirm = v
	return a
}

// Run attaches the server-side handler for a custom action.
func (a Action) Run(fn ActionFunc) Action {
	a.run = fn
	return a
}

// Authorize overrides the default Update-policy gate for this action.
func (a Action) Authorize(fn AuthorizeFunc) Action {
	a.authorize = fn
	return a
}

// Handler returns the custom Run callback, if any.
func (a Action) Handler() ActionFunc { return a.run }

// Authorizer returns the optional Authorize callback.
func (a Action) Authorizer() AuthorizeFunc { return a.authorize }

// IsBuiltin reports whether this action is handled by the SPA (edit/delete).
func (a Action) IsBuiltin() bool { return a.Builtin != "" }

// Schema returns a JSON-safe copy without handlers.
func (a Action) Schema() Action {
	return Action{
		Name:    a.Name,
		Label:   a.Label,
		Icon:    a.Icon,
		Color:   a.Color,
		Confirm: a.Confirm,
		Builtin: a.Builtin,
	}
}
