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
