# Changelog

## Unreleased

## 0.1.2 — 2026-12-14

- Enable GitHub Pages (Actions source) and link the docs site from the README.
- Set the GitHub repository description and homepage URL.

## 0.1.1 — 2026-12-14

- Filament-style table row `Actions()` (full replaceable slice; default Edit/Delete).
- Custom actions via `POST /api/{resource}/records/{id}/actions/{name}` with optional confirm + JSON result (e.g. one-time password reveal).
- Resource lifecycle hooks: `MutateDataBeforeCreate` / `MutateDataBeforeSave`, `BeforeCreate` / `AfterCreate`, `BeforeSave` / `AfterSave`, `BeforeDelete` / `AfterDelete`.
- Smarter list column widths: compact fixed columns; textarea/text absorb leftover space.
- Blog Users example: regenerate-password action and password hashing mutate hooks.

## 0.1.0 — 2026-12-14

- Initial admin panels, resources, CRUD, policies, and package/host login.
- Model-driven `forms.FromModel` / `tables.FromModel` scaffolds and fluent field APIs.
- Multi-panel SPA (Blueprint.js): list, inline edit, form pane/page, sort, infinite scroll.
- Resource labels, nav icon/caption, form headings, and create-button captions.
- `make:admin-panel`, `make:admin-resource`, and `make:admin-policy` scaffolds.
- Example blog app, docs, and Pages site.
