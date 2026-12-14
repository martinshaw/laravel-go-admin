package admin_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/schema"
	"go.laravel.com/web"

	"github.com/martinshaw/laravel-go-admin"
	"github.com/martinshaw/laravel-go-admin/forms"
	"github.com/martinshaw/laravel-go-admin/tables"
)

type User struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	Password      string    `json:"-"`
	RememberToken *string   `json:"-"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (u User) AuthIdentifier() string { return strconv.FormatInt(u.ID, 10) }
func (u User) AuthPassword() string   { return u.Password }
func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}
	return *u.RememberToken
}

type Post struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Body      *string   `json:"body"`
	Published bool      `json:"published"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type PostResource struct{}

func (PostResource) Model() any { return Post{} }
func (PostResource) Form() forms.Schema {
	return forms.FromModel(Post{})
}
func (PostResource) Table() tables.Schema {
	return tables.FromModel(Post{})
}

type UserResource struct{}

func (UserResource) Model() any           { return User{} }
func (UserResource) Form() forms.Schema   { return forms.FromModel(User{}) }
func (UserResource) Table() tables.Schema { return tables.FromModel(User{}) }
func (UserResource) Slug() string         { return "users" }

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

func laraveltestFormPage(t testing.TB) *laraveltest.Client {
	t.Helper()
	return newTestAppWith(t, false, false, func(adminPanel *admin.Panel) *admin.Panel {
		return adminPanel.FormDisplay(admin.FormPage)
	})
}

func newTestApp(t testing.TB, withHostLogin bool, denyPosts bool) *laraveltest.Client {
	t.Helper()
	return newTestAppWith(t, withHostLogin, denyPosts, nil)
}

func newTestAppWith(t testing.TB, withHostLogin bool, denyPosts bool, tweak func(*admin.Panel) *admin.Panel) *laraveltest.Client {
	t.Helper()
	pkg := admin.New(func(cfg *admin.Config) {
		adminPanel := admin.NewPanel("admin").Path("/admin").BrandName("Admin").Resources(PostResource{}, UserResource{})
		if denyPosts {
			adminPanel = admin.NewPanel("admin").Path("/admin").BrandName("Admin").Resources(deniedPost{})
		}
		if tweak != nil {
			adminPanel = tweak(adminPanel)
		}
		appPanel := admin.NewPanel("app").Path("/app").BrandName("Account").Resources(UserResource{})
		cfg.Panels = []*admin.Panel{adminPanel, appPanel}
	})
	opts := laravel.Options{
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations(),
		Packages:   []laravel.Package{pkg},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(auth.Session[User]{})
		},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				if withHostLogin {
					route.Get("/login", func(r *web.Request) *web.Response {
						return web.Text("host login")
					}).Name("login")
				}
			},
		},
	}
	return laraveltest.New(t, opts, laraveltest.RefreshDatabase, laraveltest.Env(map[string]string{
		"DATABASE_URL": "sqlite::memory:",
	}))
}

type deniedPost struct{ PostResource }

func (deniedPost) Policy() admin.Policy {
	return admin.Policy{
		ViewAny: func(r *web.Request) error { return auth.Allow(false) },
	}
}

func seedUser(t testing.TB, client *laraveltest.Client) User {
	t.Helper()
	hashed, err := hash.Make(client.Context(), "password")
	if err != nil {
		t.Fatal(err)
	}
	user := User{Name: "Ada", Email: "ada@example.com", Password: hashed}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	return user
}
