# Resources

A resource implements `Model()`, `Form()`, and `Table()`. Optional: `Slug()`, labels, nav icon/caption, `Policy()`, `FormDisplay()`, `FormHeading()`, `CreateButtonLabel()`.

Empty form/table schemas fall back to `forms.FromModel` / `tables.FromModel` using the model’s exported columns (skipping `ID`, timestamps, `json:"-"`, relationships).

## Labels (singular / plural)

Defaults come from the model type name (`Post` → singular `Post`, plural `Posts`). Override with optional methods:

```go
func (PostResource) Label() string       { return "Article" }  // singular
func (PostResource) PluralLabel() string { return "Articles" } // list heading + default sidebar caption
```

## Sidebar (navigation)

Caption defaults to `PluralLabel()` (or the pluralized model noun). Icon defaults to Blueprint `"th"`.

```go
func (PostResource) NavigationLabel() string { return "All posts" }
func (PostResource) NavigationIcon() string  { return "document" } // Blueprint icon name
func (PostResource) NavigationSort() int     { return 10 }
```

## Create button

Defaults to `Create {Label}` (for example `Create Post`). Override with:

```go
func (PostResource) CreateButtonLabel() string { return "New article" }
```

## Form display and heading

`FormDisplay()` may return `admin.FormPane` or `admin.FormPage` to override the panel default for that resource’s create/edit UI.

`FormHeading(operation, record)` customizes the create/edit title. Default edit title is `Edit {Label} {ID}` — see [Forms](forms.md#form-heading).
