package forms

import (
	"github.com/martinshaw/laravel-go-admin/inspect"
)

// Schema is a list of form fields for create/edit.
type Schema struct {
	Fields []Field `json:"fields"`
}

// Field is the JSON payload the SPA renders.
type Field struct {
	Name          string            `json:"name"`
	Type          string            `json:"type"`
	Label         string            `json:"label"`
	HelperText    string            `json:"helperText,omitempty"`
	Hint          string            `json:"hint,omitempty"`
	Placeholder   string            `json:"placeholder,omitempty"`
	Default       any               `json:"default,omitempty"`
	Required      bool              `json:"required,omitempty"`
	Disabled      bool              `json:"disabled,omitempty"`
	ReadOnly      bool              `json:"readOnly,omitempty"`
	HiddenOn      []string          `json:"hiddenOn,omitempty"`
	ColumnSpan    int               `json:"columnSpan,omitempty"`
	Options       map[string]string `json:"options,omitempty"`
	MinLength     *int              `json:"minLength,omitempty"`
	MaxLength     *int              `json:"maxLength,omitempty"`
	MinValue      *float64          `json:"minValue,omitempty"`
	MaxValue      *float64          `json:"maxValue,omitempty"`
	Prefix        string            `json:"prefix,omitempty"`
	Suffix        string            `json:"suffix,omitempty"`
	Autocomplete  string            `json:"autocomplete,omitempty"`
	Autofocus     bool              `json:"autofocus,omitempty"`
	Revealable    bool              `json:"revealable,omitempty"`
	Rows          int               `json:"rows,omitempty"`
	Inline        bool              `json:"inline,omitempty"`
	Accepted      bool              `json:"accepted,omitempty"`
	Native        bool              `json:"native,omitempty"`
	Unique        *Unique           `json:"unique,omitempty"`
	InputType     string            `json:"inputType,omitempty"`
	DisplayFormat string            `json:"displayFormat,omitempty"`
}

// Unique is uniqueness validation against a table/column.
type Unique struct {
	Table  string `json:"table,omitempty"`
	Column string `json:"column,omitempty"`
}

// New builds a schema from fields.
func New(fields ...Field) Schema {
	return Schema{Fields: fields}
}

// FromModel builds a schema from a Laravel Go model struct's attributes.
func FromModel(model any) Schema {
	attrs := inspect.FieldsFromValue(model)
	fields := make([]Field, 0, len(attrs))
	for _, a := range attrs {
		fields = append(fields, FieldFromInspect(a))
	}
	return Schema{Fields: fields}
}

// FieldFromInspect maps an inspect.Field onto a form field with sensible defaults.
func FieldFromInspect(a inspect.Field) Field {
	f := Field{
		Name:     a.Column,
		Label:    a.Label,
		Required: a.Required,
	}
	switch a.Kind {
	case inspect.KindEmail:
		f.Type = "text"
		f.InputType = "email"
	case inspect.KindPassword:
		f.Type = "text"
		f.InputType = "password"
		f.Revealable = true
		f.HiddenOn = []string{"edit"}
		f.Required = false
	case inspect.KindURL:
		f.Type = "text"
		f.InputType = "url"
	case inspect.KindInteger:
		f.Type = "text"
		f.InputType = "integer"
	case inspect.KindNumeric:
		f.Type = "text"
		f.InputType = "numeric"
	case inspect.KindTextarea:
		f.Type = "textarea"
		f.Rows = 4
	case inspect.KindToggle:
		f.Type = "toggle"
	case inspect.KindDate:
		f.Type = "date"
	default:
		f.Type = "text"
		f.InputType = "text"
	}
	return f
}

func (s Schema) Names() []string {
	names := make([]string, 0, len(s.Fields))
	for _, f := range s.Fields {
		names = append(names, f.Name)
	}
	return names
}

func (s Schema) Visible(operation string) []Field {
	var out []Field
	for _, f := range s.Fields {
		hidden := false
		for _, op := range f.HiddenOn {
			if op == operation {
				hidden = true
				break
			}
		}
		if !hidden {
			out = append(out, f)
		}
	}
	return out
}
