package tables

import (
	"github.com/martinshaw/laravel-go-admin/inspect"
	"go.laravel.com/str"
)

// Schema describes the list table.
type Schema struct {
	Columns []Column `json:"columns"`
}

// Column is a table column.
type Column struct {
	Name       string `json:"name"`
	Label      string `json:"label"`
	Type       string `json:"type"`
	Sortable   bool   `json:"sortable,omitempty"`
	Searchable bool   `json:"searchable,omitempty"`
}

func New(columns ...Column) Schema {
	return Schema{Columns: columns}
}

func Text(name string) Column {
	label := str.Headline(name)
	if name == "id" {
		label = "ID"
	}
	return Column{Name: name, Label: label, Type: "text"}
}

func Boolean(name string) Column {
	return Column{Name: name, Label: str.Headline(name), Type: "boolean"}
}

func (c Column) WithLabel(v string) Column { c.Label = v; return c }
func (c Column) Sort() Column              { c.Sortable = true; return c }
func (c Column) Search() Column            { c.Searchable = true; return c }

// FromModel builds columns from a Laravel Go model struct's attributes.
func FromModel(model any) Schema {
	attrs := inspect.FieldsFromValue(model)
	cols := make([]Column, 0, len(attrs)+1)
	cols = append(cols, Text("id").Sort())
	for _, a := range attrs {
		if a.Kind == inspect.KindPassword {
			continue
		}
		c := Column{
			Name:  a.Column,
			Label: a.Label,
			Type:  columnType(a.Kind),
		}
		switch a.Kind {
		case inspect.KindText, inspect.KindEmail:
			c.Searchable = true
			c.Sortable = true
		case inspect.KindTextarea:
			c.Searchable = true
		default:
			c.Sortable = true
		}
		cols = append(cols, c)
	}
	return Schema{Columns: cols}
}

func (s Schema) SearchableNames() []string {
	var names []string
	for _, c := range s.Columns {
		if c.Searchable {
			names = append(names, c.Name)
		}
	}
	return names
}

func columnType(kind inspect.Kind) string {
	switch kind {
	case inspect.KindToggle:
		return "boolean"
	case inspect.KindDate:
		return "date"
	case inspect.KindInteger:
		return "integer"
	case inspect.KindNumeric:
		return "numeric"
	case inspect.KindEmail:
		return "email"
	case inspect.KindURL:
		return "url"
	case inspect.KindTextarea:
		return "textarea"
	default:
		return "text"
	}
}
