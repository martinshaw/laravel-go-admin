package admin

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/martinshaw/laravel-go-admin/forms"
	"github.com/martinshaw/laravel-go-admin/inspect"
	"github.com/martinshaw/laravel-go-admin/tables"
	"go.laravel.com/str"
)

// Resource is a CRUD UI bound to one Laravel Go model, registered on one panel.
type Resource interface {
	Model() any
	Form() forms.Schema
	Table() tables.Schema
}

// ResourceMeta is optional labels, slug, nav, and policy.
type ResourceMeta interface {
	Slug() string
}

type labeled interface {
	Label() string
}
type pluralLabeled interface {
	PluralLabel() string
}

// NavigationLabel optionally overrides the sidebar caption (defaults to PluralLabel / plural model noun).
type NavigationLabel interface {
	NavigationLabel() string
}

// NavigationIcon optionally sets the Blueprint icon name for the sidebar item (default "th").
type NavigationIcon interface {
	NavigationIcon() string
}

type navSorted interface {
	NavigationSort() int
}
type titled interface {
	RecordTitleAttribute() string
}
type policed interface {
	Policy() Policy
}
type formDisplayer interface {
	FormDisplay() string
}

// FormHeading optionally customizes the create/edit form title.
// operation is "create" or "edit". record is the loaded model on edit, nil on create.
type FormHeading interface {
	FormHeading(operation string, record any) string
}

// CreateButtonLabel optionally customizes the list "Create …" button (and create submit) caption.
// Empty return keeps the default "Create {Label}".
type CreateButtonLabel interface {
	CreateButtonLabel() string
}

// HasActions optionally replaces the default table row actions ([Edit, Delete]).
// Return a full Filament-style slice; include tables.EditAction / tables.DeleteAction to keep them.
type HasActions interface {
	Actions() []tables.Action
}

type boundResource struct {
	raw   Resource
	panel *Panel
}

func (b boundResource) slug() string {
	if m, ok := b.raw.(ResourceMeta); ok {
		if s := m.Slug(); s != "" {
			return s
		}
	}
	t := reflect.TypeOf(b.raw.Model())
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == nil {
		return "records"
	}
	return str.Plural(str.Snake(t.Name()))
}

func (b boundResource) label() string {
	if m, ok := b.raw.(labeled); ok {
		if s := m.Label(); s != "" {
			return s
		}
	}
	t := reflect.TypeOf(b.raw.Model())
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == nil {
		return "Record"
	}
	return str.Headline(t.Name())
}

func (b boundResource) plural() string {
	if m, ok := b.raw.(pluralLabeled); ok {
		if s := m.PluralLabel(); s != "" {
			return s
		}
	}
	return str.Plural(b.label())
}

func (b boundResource) navLabel() string {
	if m, ok := b.raw.(NavigationLabel); ok {
		if s := strings.TrimSpace(m.NavigationLabel()); s != "" {
			return s
		}
	}
	return b.plural()
}

func (b boundResource) navIcon() string {
	if m, ok := b.raw.(NavigationIcon); ok {
		if s := strings.TrimSpace(m.NavigationIcon()); s != "" {
			return s
		}
	}
	return "th"
}

func (b boundResource) navSort() int {
	if m, ok := b.raw.(navSorted); ok {
		return m.NavigationSort()
	}
	return 0
}

func (b boundResource) titleAttr() string {
	if m, ok := b.raw.(titled); ok {
		if s := m.RecordTitleAttribute(); s != "" {
			return s
		}
	}
	form := b.form()
	for _, f := range form.Fields {
		if f.Name == "name" || f.Name == "title" || f.Name == "email" {
			return f.Name
		}
	}
	if len(form.Fields) > 0 {
		return form.Fields[0].Name
	}
	return "id"
}

func (b boundResource) policy() Policy {
	if m, ok := b.raw.(policed); ok {
		return m.Policy()
	}
	return Policy{}
}

func (b boundResource) formDisplay() string {
	if m, ok := b.raw.(formDisplayer); ok {
		switch strings.ToLower(strings.TrimSpace(m.FormDisplay())) {
		case FormPage:
			return FormPage
		case FormPane:
			return FormPane
		}
	}
	if b.panel != nil && b.panel.formDisplay == FormPage {
		return FormPage
	}
	return FormPane
}

func (b boundResource) formHeading(operation string, record any) string {
	if m, ok := b.raw.(FormHeading); ok {
		if s := strings.TrimSpace(m.FormHeading(operation, record)); s != "" {
			return s
		}
	}
	label := b.label()
	if operation == "create" || record == nil {
		return "Create " + label
	}
	if id := recordIDString(record); id != "" {
		return "Edit " + label + " " + id
	}
	return "Edit " + label
}

func (b boundResource) createButtonLabel() string {
	if m, ok := b.raw.(CreateButtonLabel); ok {
		if s := strings.TrimSpace(m.CreateButtonLabel()); s != "" {
			return s
		}
	}
	return "Create " + b.label()
}

func recordIDString(record any) string {
	v := reflect.ValueOf(record)
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return ""
		}
		v = v.Elem()
	}
	if !v.IsValid() || v.Kind() != reflect.Struct {
		return ""
	}
	if f := v.FieldByName("ID"); f.IsValid() && f.CanInterface() {
		return strings.TrimSpace(fmt.Sprint(f.Interface()))
	}
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if !sf.IsExported() {
			continue
		}
		if strings.EqualFold(sf.Name, "id") || columnOf(sf) == "id" {
			f := v.Field(i)
			if f.CanInterface() {
				return strings.TrimSpace(fmt.Sprint(f.Interface()))
			}
		}
	}
	return ""
}

func (b boundResource) form() forms.Schema {
	s := b.raw.Form()
	if len(s.Fields) == 0 {
		return forms.FromModel(b.raw.Model())
	}
	return s
}

func (b boundResource) table() tables.Schema {
	s := b.raw.Table()
	if len(s.Columns) == 0 {
		return tables.FromModel(b.raw.Model())
	}
	return s
}

func (b boundResource) actions() []tables.Action {
	if m, ok := b.raw.(HasActions); ok {
		if actions := m.Actions(); actions != nil {
			return actions
		}
	}
	return []tables.Action{tables.EditAction(), tables.DeleteAction()}
}

func (b boundResource) actionSchemas() []tables.Action {
	actions := b.actions()
	out := make([]tables.Action, 0, len(actions))
	for _, a := range actions {
		out = append(out, a.Schema())
	}
	return out
}

func (b boundResource) findAction(name string) (tables.Action, bool) {
	for _, a := range b.actions() {
		if a.Name == name {
			return a, true
		}
	}
	return tables.Action{}, false
}

func (b boundResource) tableName() string {
	return inspect.TableName(b.raw.Model())
}
