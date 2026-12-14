# laravel-go-admin

[![CI](https://github.com/martinshaw/laravel-go-admin/actions/workflows/ci.yml/badge.svg)](https://github.com/martinshaw/laravel-go-admin/actions/workflows/ci.yml)
[![Go](https://img.shields.io/github/go-mod/go-version/martinshaw/laravel-go-admin)](go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Admin panels for [Laravel Go](https://laravel.com/go): one app, many panels, many resources, each mapped to a model. Schema-driven React UI built with Blueprint.js.

**Module:** `github.com/martinshaw/laravel-go-admin`

## Install

```bash
go get github.com/martinshaw/laravel-go-admin
```

```go
Packages: []laravel.Package{
    admin.New(func(cfg *admin.Config) {
        cfg.Panels = []*admin.Panel{
            admin.NewPanel("admin").
                Path("/admin").
                BrandName("Admin").
                Resources(PostResource{}),
        }
    }),
},
```

Append `auth.Session[models.User]{}` to the web middleware group.

## Resources from models

`Form()` / `Table()` can be generated from the model struct:

```go
func (PostResource) Model() any { return models.Post{} }
func (PostResource) Form() forms.Schema { return forms.FromModel(models.Post{}) }
func (PostResource) Table() tables.Schema { return tables.FromModel(models.Post{}) }
```

Or scaffold them (always prepopulated from model attributes):

```bash
laravel make:admin-panel admin
laravel make:admin-resource Post --panel=admin
```

## Docs

- [Getting started](docs/getting-started.md)
- [Panels](docs/panels.md)
- [Resources](docs/resources.md)
- [Commands](docs/commands.md)
- [Authorization](docs/authorization.md)
- [Login](docs/login.md)
- [Forms](docs/forms.md)
- [Tables](docs/tables.md)
- [Examples](docs/examples.md)

## License

MIT
