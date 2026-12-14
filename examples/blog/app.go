package main

import (
	"context"
	"github.com/martinshaw/laravel-go-admin"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/schema"
)

func newPackage() *admin.Package {
	return admin.New(func(cfg *admin.Config) {
		cfg.Panels = []*admin.Panel{
			admin.NewPanel("admin").
				Path("/admin").
				BrandName("Blog Admin").
				Resources(PostResource{}, UserResource{}),
			admin.NewPanel("app").
				Path("/app").
				BrandName("Account").
				Resources(UserResource{}),
		}
	})
}

func migrations() []db.Migration {
	return []db.Migration{
		{Name: "create_users", Run: func(ctx context.Context) error {
			return schema.Create(ctx, "users", func(table *schema.Blueprint) {
				table.ID()
				table.String("name")
				table.String("email").Unique()
				table.String("password")
				table.RememberToken()
				table.Timestamps()
			})
		}},
		{Name: "create_posts", Run: func(ctx context.Context) error {
			return schema.Create(ctx, "posts", func(table *schema.Blueprint) {
				table.ID()
				table.String("title")
				table.Text("body").Nullable()
				table.Boolean("published").Default(false)
				table.Timestamps()
			})
		}},
	}
}

func newApp() (*laravel.App, error) {
	pkg := newPackage()
	return laravel.New(laravel.Options{
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations(),
		Packages:   []laravel.Package{pkg},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(auth.Session[User]{})
		},
	})
}

func seed(ctx context.Context) error {
	if ok, err := model.Query[User]().Exists(ctx); err != nil || ok {
		return err
	}
	hashed, err := hash.Make(ctx, "password")
	if err != nil {
		return err
	}
	user := User{Name: "Ada Lovelace", Email: "ada@example.com", Password: hashed}
	if err := model.Create(ctx, &user); err != nil {
		return err
	}
	body := "Hello from laravel-go-admin."
	return model.Create(ctx, &Post{Title: "Welcome", Body: &body, Published: true})
}
