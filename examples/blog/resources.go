package main

import (
	"github.com/martinshaw/laravel-go-admin/forms"
	"github.com/martinshaw/laravel-go-admin/tables"
)

type PostResource struct{}

func (PostResource) Model() any             { return Post{} }
func (PostResource) Form() forms.Schema     { return forms.FromModel(Post{}) }
func (PostResource) Table() tables.Schema   { return tables.FromModel(Post{}) }
func (PostResource) NavigationIcon() string { return "document" }

type UserResource struct{}

func (UserResource) Model() any             { return User{} }
func (UserResource) Form() forms.Schema     { return forms.FromModel(User{}) }
func (UserResource) Table() tables.Schema   { return tables.FromModel(User{}) }
func (UserResource) Slug() string           { return "users" }
func (UserResource) NavigationIcon() string { return "people" }
