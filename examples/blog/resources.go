package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"github.com/martinshaw/laravel-go-admin/forms"
	"github.com/martinshaw/laravel-go-admin/tables"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/web"
)

type PostResource struct{}

func (PostResource) Model() any             { return Post{} }
func (PostResource) Form() forms.Schema     { return forms.FromModel(Post{}) }
func (PostResource) Table() tables.Schema   { return tables.FromModel(Post{}) }
func (PostResource) NavigationIcon() string { return "document" }

type UserResource struct{}

func (UserResource) Model() any { return User{} }

func (UserResource) Form() forms.Schema {
	s := forms.FromModel(User{})
	s.Fields = append(s.Fields,
		forms.TextInput("password").Password().Require().HideOn("edit").MinLen(8),
	)
	return s
}

func (UserResource) Table() tables.Schema   { return tables.FromModel(User{}) }
func (UserResource) Slug() string           { return "users" }
func (UserResource) NavigationIcon() string { return "people" }

func (UserResource) Actions() []tables.Action {
	return []tables.Action{
		tables.NewAction("regenerate-password").
			WithLabel("Regenerate password").
			WithIcon("key").
			WithConfirm("Generate a new random password for this user? The new password will be shown once.").
			Run(regenerateUserPassword),
		tables.EditAction(),
		tables.DeleteAction(),
	}
}

func (UserResource) MutateDataBeforeCreate(r *web.Request, data map[string]any) (map[string]any, error) {
	return hashPasswordField(r, data)
}

func (UserResource) MutateDataBeforeSave(r *web.Request, data map[string]any, _ any) (map[string]any, error) {
	return hashPasswordField(r, data)
}

func hashPasswordField(r *web.Request, data map[string]any) (map[string]any, error) {
	raw, ok := data["password"]
	if !ok || raw == nil {
		return data, nil
	}
	plain := strings.TrimSpace(fmt.Sprint(raw))
	if plain == "" {
		delete(data, "password")
		return data, nil
	}
	hashed, err := hash.Make(r, plain)
	if err != nil {
		return nil, err
	}
	data["password"] = hashed
	return data, nil
}

func regenerateUserPassword(ctx tables.ActionContext) (any, error) {
	user, ok := ctx.Record.(*User)
	if !ok || user == nil {
		return nil, fmt.Errorf("unexpected user record")
	}
	plain, err := randomPassword(16)
	if err != nil {
		return nil, err
	}
	hashed, err := hash.Make(ctx.Request, plain)
	if err != nil {
		return nil, err
	}
	_, err = db.Table("users").Where("id", "=", user.ID).Update(ctx.Request, db.Values{
		"password":   hashed,
		"updated_at": time.Now().UTC(),
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"password": plain}, nil
}

func randomPassword(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	// URL-safe, no padding — fine for a one-time admin reveal.
	return base64.RawURLEncoding.EncodeToString(buf), nil
}
