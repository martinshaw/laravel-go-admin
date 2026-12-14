package admin

import (
	"fmt"
	"net/mail"
	"strconv"
	"strings"

	"github.com/martinshaw/laravel-go-admin/forms"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

func (b boundResource) validate(r *web.Request, values map[string]any, operation, ignoreID string) (map[string]any, error) {
	errs := map[string][]string{}
	out := map[string]any{}
	for _, f := range b.form().Visible(operation) {
		raw, ok := values[f.Name]
		if !ok {
			raw = values[strings.ReplaceAll(f.Name, "_", "")]
		}
		if f.Type == "toggle" || f.Type == "checkbox" {
			out[f.Name] = asBool(raw)
			if f.Accepted && !asBool(raw) {
				errs[f.Name] = append(errs[f.Name], "Must be accepted.")
			}
			continue
		}
		s := strings.TrimSpace(fmt.Sprint(raw))
		if raw == nil {
			s = ""
		}
		if f.Required && s == "" {
			errs[f.Name] = append(errs[f.Name], "Required.")
			continue
		}
		if s == "" {
			continue
		}
		switch f.InputType {
		case "email":
			if _, err := mail.ParseAddress(s); err != nil {
				errs[f.Name] = append(errs[f.Name], "Must be a valid email.")
			}
		case "url":
			if !strings.Contains(s, ".") {
				errs[f.Name] = append(errs[f.Name], "Must be a valid URL.")
			}
		case "integer":
			if _, err := strconv.ParseInt(s, 10, 64); err != nil {
				errs[f.Name] = append(errs[f.Name], "Must be an integer.")
			}
		case "numeric":
			if _, err := strconv.ParseFloat(s, 64); err != nil {
				errs[f.Name] = append(errs[f.Name], "Must be a number.")
			}
		}
		if f.MinLength != nil && len(s) < *f.MinLength {
			errs[f.Name] = append(errs[f.Name], fmt.Sprintf("Min length is %d.", *f.MinLength))
		}
		if f.MaxLength != nil && len(s) > *f.MaxLength {
			errs[f.Name] = append(errs[f.Name], fmt.Sprintf("Max length is %d.", *f.MaxLength))
		}
		if len(f.Options) > 0 {
			if _, ok := f.Options[s]; !ok {
				errs[f.Name] = append(errs[f.Name], "Invalid option.")
			}
		}
		if f.Unique != nil {
			table := f.Unique.Table
			if table == "" {
				table = b.tableName()
			}
			col := f.Unique.Column
			if col == "" {
				col = f.Name
			}
			q := db.Table(table).Where(col, "=", s)
			if ignoreID != "" {
				q = q.Where("id", "!=", ignoreID)
			}
			exists, err := q.Exists(r)
			if err != nil {
				return nil, err
			}
			if exists {
				errs[f.Name] = append(errs[f.Name], "Already taken.")
			}
		}
		out[f.Name] = coerce(f, raw)
	}
	if len(errs) > 0 {
		fields := make(validation.Errors, 0, len(errs))
		for _, f := range b.form().Visible(operation) {
			if msgs := errs[f.Name]; len(msgs) > 0 {
				fields = append(fields, validation.FieldError{Field: f.Name, Messages: msgs})
			}
		}
		return nil, &web.InputError{Fields: fields}
	}
	return out, nil
}

func coerce(f forms.Field, raw any) any {
	s := strings.TrimSpace(fmt.Sprint(raw))
	switch f.InputType {
	case "integer":
		n, _ := strconv.ParseInt(s, 10, 64)
		return n
	case "numeric":
		n, _ := strconv.ParseFloat(s, 64)
		return n
	}
	if f.Type == "toggle" || f.Type == "checkbox" {
		return asBool(raw)
	}
	return s
}
