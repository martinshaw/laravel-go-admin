package admin_test

import (
	"fmt"
	"strconv"
	"sync"
	"testing"

	"github.com/martinshaw/laravel-go-admin"
	"github.com/martinshaw/laravel-go-admin/forms"
	"github.com/martinshaw/laravel-go-admin/tables"
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func TestListMetaIncludesDefaultActions(t *testing.T) {
	client := newTestApp(t, false, false)
	user := seedUser(t, client)
	as := client.ActingAs(&user)

	res := as.Get("/admin/api/posts")
	res.AssertOK()
	res.AssertJSONPath("meta.actions.0.builtin", "edit")
	res.AssertJSONPath("meta.actions.1.builtin", "delete")
}

type hookedPostResource struct {
	mu    sync.Mutex
	steps []string
}

func (r *hookedPostResource) Model() any           { return Post{} }
func (r *hookedPostResource) Form() forms.Schema   { return forms.FromModel(Post{}) }
func (r *hookedPostResource) Table() tables.Schema { return tables.FromModel(Post{}) }
func (r *hookedPostResource) Slug() string         { return "posts" }

func (r *hookedPostResource) note(step string) {
	r.mu.Lock()
	r.steps = append(r.steps, step)
	r.mu.Unlock()
}

func (r *hookedPostResource) MutateDataBeforeCreate(_ *web.Request, data map[string]any) (map[string]any, error) {
	r.note("mutateCreate")
	data["title"] = fmt.Sprint(data["title"]) + "!"
	return data, nil
}

func (r *hookedPostResource) BeforeCreate(_ *web.Request, _ any) error {
	r.note("beforeCreate")
	return nil
}

func (r *hookedPostResource) AfterCreate(_ *web.Request, _ any) error {
	r.note("afterCreate")
	return nil
}

func (r *hookedPostResource) BeforeSave(_ *web.Request, _ any) error {
	r.note("beforeSave")
	return nil
}

func (r *hookedPostResource) AfterSave(_ *web.Request, _ any) error {
	r.note("afterSave")
	return nil
}

func (r *hookedPostResource) MutateDataBeforeSave(_ *web.Request, data map[string]any, _ any) (map[string]any, error) {
	r.note("mutateSave")
	return data, nil
}

func (r *hookedPostResource) BeforeDelete(_ *web.Request, _ any) error {
	r.note("beforeDelete")
	return nil
}

func (r *hookedPostResource) AfterDelete(_ *web.Request, _ any) error {
	r.note("afterDelete")
	return nil
}

func (r *hookedPostResource) Actions() []tables.Action {
	return []tables.Action{
		tables.EditAction(),
		tables.NewAction("publish").
			WithLabel("Publish").
			WithIcon("tick").
			Run(func(ctx tables.ActionContext) (any, error) {
				post, ok := ctx.Record.(*Post)
				if !ok || post == nil {
					return nil, fmt.Errorf("bad record")
				}
				post.Published = true
				if err := model.Save(ctx.Request, post); err != nil {
					return nil, err
				}
				return map[string]any{"published": true}, nil
			}),
		tables.DeleteAction(),
	}
}

func TestLifecycleHooksAndCustomAction(t *testing.T) {
	hooked := &hookedPostResource{}
	client := newTestAppWith(t, false, false, func(*admin.Panel) *admin.Panel {
		return admin.NewPanel("admin").Path("/admin").BrandName("Admin").Resources(hooked, UserResource{})
	})
	user := seedUser(t, client)
	as := client.ActingAs(&user)

	as.Get("/admin/api/posts").
		AssertOK().
		AssertJSONPath("meta.actions.1.name", "publish")

	as.PostJSON("/admin/api/posts", map[string]any{
		"title":     "Hello",
		"body":      "World",
		"published": false,
	}).AssertCreated()

	posts, err := model.Query[Post]().Get(client.Context())
	if err != nil || len(posts) != 1 {
		t.Fatalf("posts: %v %#v", err, posts)
	}
	if posts[0].Title != "Hello!" {
		t.Fatalf("mutate did not rewrite title: %q", posts[0].Title)
	}

	id := strconv.FormatInt(posts[0].ID, 10)
	as.PutJSON("/admin/api/posts/records/"+id, map[string]any{
		"title":     "Hello!",
		"body":      "World",
		"published": false,
	}).AssertOK()

	as.PostJSON("/admin/api/posts/records/"+id+"/actions/publish", map[string]any{}).
		AssertOK().
		AssertJSONPath("published", true)

	got, err := model.Find[Post](client.Context(), posts[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Published {
		t.Fatal("publish action did not update record")
	}

	as.Delete("/admin/api/posts/records/" + id).AssertNoContent()

	hooked.mu.Lock()
	steps := append([]string(nil), hooked.steps...)
	hooked.mu.Unlock()
	want := []string{
		"mutateCreate", "beforeCreate", "beforeSave", "afterCreate", "afterSave",
		"mutateSave", "beforeSave", "afterSave",
		"beforeDelete", "afterDelete",
	}
	if len(steps) != len(want) {
		t.Fatalf("steps=%v want=%v", steps, want)
	}
	for i := range want {
		if steps[i] != want[i] {
			t.Fatalf("steps=%v want=%v", steps, want)
		}
	}
}

type gatedPostResource struct {
	PostResource
}

func (gatedPostResource) Policy() admin.Policy {
	return admin.Policy{
		Update: func(*web.Request, any) error { return auth.Allow(false) },
	}
}

func (gatedPostResource) Actions() []tables.Action {
	return []tables.Action{
		tables.EditAction(),
		tables.NewAction("publish").
			WithLabel("Publish").
			Run(func(tables.ActionContext) (any, error) {
				return map[string]any{"published": true}, nil
			}),
		tables.DeleteAction(),
	}
}

func TestCustomActionDeniedByUpdatePolicy(t *testing.T) {
	client := newTestAppWith(t, false, false, func(*admin.Panel) *admin.Panel {
		return admin.NewPanel("admin").Path("/admin").BrandName("Admin").Resources(gatedPostResource{}, UserResource{})
	})
	user := seedUser(t, client)
	as := client.ActingAs(&user)

	post := Post{Title: "Hello", Published: false}
	if err := model.Create(client.Context(), &post); err != nil {
		t.Fatal(err)
	}
	id := strconv.FormatInt(post.ID, 10)
	as.PostJSON("/admin/api/posts/records/"+id+"/actions/publish", map[string]any{}).
		AssertForbidden()
}
