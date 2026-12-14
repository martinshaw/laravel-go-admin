# Examples

`examples/blog` is a SQLite app with `/admin` (posts + users) and `/app` (users). Seed user: `ada@example.com` / `password`.

The Users resource demonstrates platform extensibility: `Actions()` adds **Regenerate password** (shows the new plaintext once), and `MutateDataBeforeCreate` / `MutateDataBeforeSave` hash the create-form password.
