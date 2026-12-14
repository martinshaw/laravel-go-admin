package forms

func TextInput(name string) Field {
	return Field{Name: name, Type: "text", Label: title(name), InputType: "text"}
}

func Textarea(name string) Field {
	return Field{Name: name, Type: "textarea", Label: title(name), Rows: 4}
}

func Select(name string) Field {
	return Field{Name: name, Type: "select", Label: title(name)}
}

func Checkbox(name string) Field {
	return Field{Name: name, Type: "checkbox", Label: title(name), Inline: true}
}

func Toggle(name string) Field {
	return Field{Name: name, Type: "toggle", Label: title(name)}
}

func DatePicker(name string) Field {
	return Field{Name: name, Type: "date", Label: title(name)}
}

func (f Field) WithLabel(v string) Field { f.Label = v; return f }
func (f Field) Helper(v string) Field    { f.HelperText = v; return f }
func (f Field) WithHint(v string) Field  { f.Hint = v; return f }
func (f Field) WithPlaceholder(v string) Field {
	f.Placeholder = v
	return f
}
func (f Field) DefaultValue(v any) Field { f.Default = v; return f }
func (f Field) Require() Field           { f.Required = true; return f }
func (f Field) Disable() Field           { f.Disabled = true; return f }
func (f Field) SetReadOnly() Field       { f.ReadOnly = true; return f }
func (f Field) HideOn(ops ...string) Field {
	f.HiddenOn = ops
	return f
}
func (f Field) Span(n int) Field { f.ColumnSpan = n; return f }
func (f Field) Email() Field     { f.InputType = "email"; return f }
func (f Field) Numeric() Field   { f.InputType = "numeric"; return f }
func (f Field) Integer() Field   { f.InputType = "integer"; return f }
func (f Field) Password() Field {
	f.InputType = "password"
	f.Revealable = true
	return f
}
func (f Field) Tel() Field { f.InputType = "tel"; return f }
func (f Field) URL() Field { f.InputType = "url"; return f }
func (f Field) Input(t string) Field {
	f.InputType = t
	return f
}
func (f Field) MinLen(n int) Field {
	f.MinLength = &n
	return f
}
func (f Field) MaxLen(n int) Field {
	f.MaxLength = &n
	return f
}
func (f Field) Min(n float64) Field {
	f.MinValue = &n
	return f
}
func (f Field) Max(n float64) Field {
	f.MaxValue = &n
	return f
}
func (f Field) WithPrefix(v string) Field { f.Prefix = v; return f }
func (f Field) WithSuffix(v string) Field { f.Suffix = v; return f }
func (f Field) AutoComplete(v string) Field {
	f.Autocomplete = v
	return f
}
func (f Field) Focus() Field         { f.Autofocus = true; return f }
func (f Field) Reveal() Field        { f.Revealable = true; return f }
func (f Field) WithRows(n int) Field { f.Rows = n; return f }
func (f Field) SetInline() Field     { f.Inline = true; return f }
func (f Field) Accept() Field        { f.Accepted = true; return f }
func (f Field) SetNative() Field     { f.Native = true; return f }
func (f Field) WithOptions(opts map[string]string) Field {
	f.Options = opts
	return f
}
func (f Field) UniqueOn(table, column string) Field {
	f.Unique = &Unique{Table: table, Column: column}
	return f
}

func title(name string) string {
	if name == "" {
		return ""
	}
	b := make([]rune, 0, len(name)+4)
	for i, r := range name {
		if r == '_' {
			b = append(b, ' ')
			continue
		}
		if i == 0 || name[i-1] == '_' {
			if r >= 'a' && r <= 'z' {
				r -= 32
			}
		}
		b = append(b, r)
	}
	return string(b)
}
