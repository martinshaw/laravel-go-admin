# How it works

`admin.New` registers web routes per panel path, embeds the SPA at `/vendor/admin/`, and JSON endpoints for list/create/update/delete. The SPA is React, React Router, and Blueprint.js (`style.css` is Blueprint’s stylesheet plus a small shell layout). A stable shell layout stays mounted while route outlets swap; form and table schemas come from Go (`forms.FromModel` / `tables.FromModel` or handwritten fluent fields).

The admin UI is self-contained (embedded assets + JSON API) so host apps do not need Vite or Inertia to use the package. Host applications may still use Laravel Go’s Inertia stack for their own pages.
