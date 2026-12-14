# Forms

Fluent fields: `TextInput`, `Textarea`, `Select`, `Checkbox`, `Toggle`, `DatePicker`.

`forms.FromModel(models.Post{})` maps struct types: `string` → text (email/url/password/textarea by name), `bool` → toggle, integers → integer, floats → numeric, `time.Time` → date picker.

## Customize a model scaffold

`FromModel` returns a `forms.Schema` with a `Fields` slice. Mutate that slice (or build with `forms.New`) to rename labels, drop fields, or append extras. There is no `Except` / `Only` helper yet.

**Rename**

```go
func (PostResource) Form() forms.Schema {
	s := forms.FromModel(Post{})
	for i := range s.Fields {
		if s.Fields[i].Name == "body" {
			s.Fields[i] = s.Fields[i].WithLabel("Content")
		}
	}
	return s
}
```

**Hide**

```go
func (PostResource) Form() forms.Schema {
	s := forms.FromModel(Post{})
	out := s.Fields[:0]
	for _, f := range s.Fields {
		if f.Name == "slug" {
			continue
		}
		out = append(out, f)
	}
	s.Fields = out
	return s
}
```

Hide on create or edit only with `HideOn`:

```go
forms.TextInput("password").Password().HideOn("edit")
```

**Add**

```go
func (PostResource) Form() forms.Schema {
	s := forms.FromModel(Post{})
	s.Fields = append(s.Fields,
		forms.Select("status").WithLabel("Status").WithOptions(map[string]string{
			"draft": "Draft",
			"live":  "Live",
		}),
	)
	return s
}
```

**Declare explicitly**

```go
func (PostResource) Form() forms.Schema {
	return forms.New(
		forms.TextInput("title").WithLabel("Headline").Require(),
		forms.Textarea("body").WithLabel("Content"),
		forms.Toggle("published").WithLabel("Live?"),
	)
}
```

Common field helpers: `WithLabel`, `Helper`, `Require`, `Disable`, `SetReadOnly`, `HideOn`, `Span`, `WithOptions`, `DefaultValue`, `Email`, `Password`, `URL`, `Integer`, `Numeric`.

## Form heading

Create defaults to `Create {Label}`. Edit defaults to `Edit {Label} {ID}` (for example `Edit Post 1`).

Override with optional `FormHeading(operation string, record any) string` on the resource. `operation` is `create` or `edit`; `record` is the loaded model on edit and `nil` on create. An empty return falls back to the default.

```go
func (PostResource) FormHeading(operation string, record any) string {
	if operation != "edit" {
		return ""
	}
	post, ok := record.(*Post) // find() always returns a pointer
	if !ok || post == nil {
		return ""
	}
	return "Edit “" + post.Title + "”"
}
```
