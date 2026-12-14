# Blog example

Two panels on one Laravel Go app:

- `/admin` — posts and users
- `/app` — users only

```bash
cd examples/blog
cp .env.example .env
go mod tidy
go run . migrate --force
go run .
```

Sign in at `/admin/login` as `ada@example.com` / `password`.
