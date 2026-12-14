package main

import (
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
)

func TestBlogAdminListsPosts(t *testing.T) {
	pkg := newPackage()
	client := laraveltest.New(t, laravel.Options{
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations(),
		Packages:   []laravel.Package{pkg},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(auth.Session[User]{})
		},
	}, laraveltest.RefreshDatabase, laraveltest.Env(map[string]string{
		"DATABASE_URL": "sqlite::memory:",
	}))
	if err := seed(client.Context()); err != nil {
		t.Fatal(err)
	}
	user, err := model.Query[User]().Where("email", "=", "ada@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Get("/admin/api/posts").AssertOK().AssertJSONPath("total", 1)
	client.ActingAs(&user).Get("/app/api/bootstrap").AssertOK().AssertJSONMissing(map[string]any{"slug": "posts"})
}
