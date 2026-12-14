# Getting started

Install the module, list `admin.New` in `Packages`, and register `auth.Session` on the web stack. Visit `/admin`, sign in, and manage resources.

Create a panel and a resource from a model:

```bash
laravel make:admin-panel admin
laravel make:admin-resource Post
```

The resource command inspects `models/Post` (or the type you choose) and writes `form.go` / `table.go` using the struct fields: strings, emails, integers, booleans, dates, and textareas.
