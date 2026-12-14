# Configuration

Configure panels in `admin.New`:

```go
admin.New(func(cfg *admin.Config) {
    cfg.Panels = []*admin.Panel{
        admin.NewPanel("admin").
            Path("/admin").
            BrandName("Admin").
            FormDisplay(admin.FormPane), // or admin.FormPage
    }
})
```

If `Panels` is empty, a default panel `admin` at `/admin` is registered.

Create/edit defaults to a right-hand pane on the table. Set `FormDisplay(admin.FormPage)` for full-page forms.
