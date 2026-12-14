# Agent guide — laravel-go-admin

Module: `github.com/martinshaw/laravel-go-admin`  
Package: `admin`  
Framework: Laravel Go (`go.laravel.com` v0.3.x), Go **1.27+**

## What this repo is

A **library package**. Host apps install it with `go get` and `Packages: []laravel.Package{admin.New(...)}`.

Hierarchy: **app → many panels → many resources → each resource maps to one model**.

Human docs live in `docs/`. Do not dump them into context.

## Read first

| File | Why |
| --- | --- |
| [admin.go](admin.go) | `Package`, `New`, `Register` |
| [panel.go](panel.go) | Multi-panel builder |
| [resource.go](resource.go) | Resource + model binding |
| [hooks.go](hooks.go) | Optional mutate / before / after lifecycle hooks |
| [tables/action.go](tables/action.go) | Filament-style row Actions |
| [inspect/fields.go](inspect/fields.go) | Model attributes → form/table kinds |
| [commands.go](commands.go) | `make:admin-panel`, `make:admin-resource`, `make:admin-policy` |
| [helpers_test.go](helpers_test.go) | laraveltest harness |

## Hard invariants

1. Resource `Model()` is a Laravel Go model struct; scaffolds always prepopulate form/table from its fields.
2. Panel IDs and paths are unique.
3. Missing policy methods allow the action.
4. Login: named host `login` route if present, else `{path}/login`.
5. Example apps: `examples/*/go.mod` with `replace => ../..`.

## Commands

```bash
go test ./...
go build ./...
for d in examples/*/; do (cd "$d" && go test ./... && go build -o /dev/null .); done
```
