# Panels

```go
admin.NewPanel("admin").
    Path("/admin").
    BrandName("Admin").
    FormDisplay(admin.FormPane). // default: right-hand pane beside the table
    CanAccess(func(r *web.Request) bool { return true }).
    Resources(PostResource{}, UserResource{})
```

Each panel has its own path, brand, access callback, resource list, and login settings. IDs and paths must be unique.

**Form display:** `FormPane` (default) opens create/edit beside the table. `FormPage` uses a dedicated page. A resource may override with `FormDisplay() string` returning `admin.FormPane` or `admin.FormPage`.
