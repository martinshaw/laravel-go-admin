package admin_test

import (
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/model"
)

func TestGuestIsRedirectedToPackageLogin(t *testing.T) {
	client := newTestApp(t, false, false)
	client.Get("/admin").AssertRedirect("/admin/login")
}

func TestGuestIsRedirectedToHostLoginWhenNamed(t *testing.T) {
	client := newTestApp(t, true, false)
	client.Get("/admin").AssertRedirect("/login")
}

func TestAuthenticatedUserCanCRUDPosts(t *testing.T) {
	client := newTestApp(t, false, false)
	user := seedUser(t, client)
	as := client.ActingAs(&user)

	as.Get("/admin").AssertOK().AssertSee("Admin")
	as.Get("/admin/api/bootstrap").
		AssertOK().
		AssertJSONPath("nav.0.slug", "posts").
		AssertJSONPath("nav.0.label", "Posts").
		AssertJSONPath("nav.0.icon", "th").
		AssertJSONPath("panel.formDisplay", "pane")

	as.Get("/admin/api/posts/schema?operation=create").
		AssertOK().
		AssertJSONPath("fields.0.name", "title").
		AssertJSONPath("heading", "Create Post")

	as.Get("/admin/api/posts").
		AssertOK().
		AssertJSONPath("meta.formDisplay", "pane").
		AssertJSONPath("meta.modelLabel", "Post").
		AssertJSONPath("meta.modelLabelPlural", "Posts").
		AssertJSONPath("meta.createLabel", "Create Post")

	as.PostJSON("/admin/api/posts", map[string]any{
		"title":     "Hello",
		"body":      "World",
		"published": true,
	}).AssertCreated()

	posts, err := model.Query[Post]().Get(client.Context())
	if err != nil || len(posts) != 1 {
		t.Fatalf("posts: %v %#v", err, posts)
	}

	as.Get("/admin/api/posts").AssertOK().AssertJSONPath("total", 1)

	id := posts[0].ID
	as.Get("/admin/api/posts/schema?operation=edit&id="+strconv.FormatInt(id, 10)).
		AssertOK().
		AssertJSONPath("heading", "Edit Post "+strconv.FormatInt(id, 10))

	as.PutJSON("/admin/api/posts/records/"+strconv.FormatInt(id, 10), map[string]any{
		"title":     "Updated",
		"body":      "World",
		"published": false,
	}).AssertOK()

	as.Delete("/admin/api/posts/records/" + strconv.FormatInt(id, 10)).AssertNoContent()
	if n, err := model.Query[Post]().Count(client.Context()); err != nil || n != 0 {
		t.Fatalf("count %d %v", n, err)
	}
}

func TestPostsDoNotAppearOnAppPanel(t *testing.T) {
	client := newTestApp(t, false, false)
	user := seedUser(t, client)
	client.ActingAs(&user).Get("/app/api/bootstrap").
		AssertOK().
		AssertJSONMissing(map[string]any{"slug": "posts"})
	client.ActingAs(&user).Get("/app/api/posts").AssertNotFound()
}

func TestDeniedPolicyHidesResource(t *testing.T) {
	client := newTestApp(t, false, true)
	user := seedUser(t, client)
	as := client.ActingAs(&user)
	as.Get("/admin/api/bootstrap").AssertOK().AssertJSONMissing(map[string]any{"slug": "posts"})
	as.Get("/admin/api/posts").AssertForbidden()
}

func TestFormDisplayPageCanBeConfiguredOnPanel(t *testing.T) {
	client := laraveltestFormPage(t)
	user := seedUser(t, client)
	as := client.ActingAs(&user)
	as.Get("/admin/api/bootstrap").AssertOK().AssertJSONPath("panel.formDisplay", "page")
	as.Get("/admin/api/posts").AssertOK().AssertJSONPath("meta.formDisplay", "page")
}

func TestPanelServesBlueprintStylesheet(t *testing.T) {
	client := newTestApp(t, false, false)
	client.Get("/admin/login").
		AssertOK().
		AssertSee("/vendor/admin/style.css").
		AssertSee("/vendor/admin/app.js")

	css := client.Get("/vendor/admin/style.css")
	css.AssertOK().AssertSee("bp6-button").AssertSee("/vendor/admin/assets/blueprint-icons")

	const marker = "/vendor/admin/assets/blueprint-icons"
	i := strings.Index(css.Body, marker)
	if i < 0 {
		t.Fatal("stylesheet missing Blueprint icon font")
	}
	rest := css.Body[i:]
	end := strings.IndexAny(rest, "?)\"'")
	if end < 0 {
		t.Fatal("could not parse Blueprint icon font URL")
	}
	client.Get(rest[:end]).AssertOK()
	client.Get("/vendor/admin/app.js").AssertOK().AssertSee("bp6")
}

func TestLoginFormSignsIn(t *testing.T) {
	client := newTestApp(t, false, false)
	seedUser(t, client)
	client.PostJSON("/admin/login", map[string]any{
		"email":    "ada@example.com",
		"password": "password",
	}).AssertOK()
}
