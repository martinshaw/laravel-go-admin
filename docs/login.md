# Login

Default: `{panel path}/login` (email, password, session `auth.Attempt`).

If the host registered a named `login` route (Laravel Go starter kit), guests are redirected there unless `Auth.UseHostLogin` overrides.

Replace credential checking with `Auth.AuthenticateUsing`.
