# Tables

`tables.FromModel` adds an `id` column plus searchable/sortable columns from model attributes. List endpoints paginate, search, and sort.

## Customize a model scaffold

Same pattern as forms: start from `tables.FromModel`, then reshape `Columns`, or declare with `tables.New`.

**Rename / hide / add**

```go
func (PostResource) Table() tables.Schema {
	s := tables.FromModel(Post{})
	out := s.Columns[:0]
	for _, c := range s.Columns {
		if c.Name == "body" {
			continue // hide
		}
		if c.Name == "published" {
			c = c.WithLabel("Live?")
		}
		out = append(out, c)
	}
	s.Columns = out
	s.Columns = append(s.Columns,
		tables.Text("author_name").WithLabel("Author").Search(),
	)
	return s
}
```

**Declare explicitly**

```go
func (PostResource) Table() tables.Schema {
	return tables.New(
		tables.Text("id").Sort(),
		tables.Text("title").WithLabel("Headline").Sort().Search(),
		tables.Boolean("published").WithLabel("Live?").Sort(),
	)
}
```

Column helpers: `WithLabel`, `Sort`, `Search`. An added column only appears if the list JSON includes that key.

## Row actions

By default the list shows **Edit** and **Delete**. Override the full slice with `Actions()` (Filament-style — include the built-ins you still want):

```go
func (UserResource) Actions() []tables.Action {
	return []tables.Action{
		tables.EditAction(),
		tables.NewAction("regenerate-password").
			WithLabel("Regenerate password").
			WithIcon("key").
			WithConfirm("Generate a new password?").
			Run(func(ctx tables.ActionContext) (any, error) {
				// update record; return JSON for the UI (e.g. map[string]any{"password": plain})
				return nil, nil
			}),
		tables.DeleteAction(),
	}
}
```

- Built-ins (`tables.EditAction`, `tables.DeleteAction`) are handled by the SPA.
- Custom actions `POST /api/{resource}/records/{id}/actions/{name}` and run `Run`. Default authorization is the resource **Update** policy; override with `Authorize(...)`.
- Fluent helpers: `WithLabel`, `WithIcon`, `WithColor` (`primary` / `success` / `warning` / `danger`), `WithConfirm`, `Run`, `Authorize`.
