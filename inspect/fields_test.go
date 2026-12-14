package inspect_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
	"time"

	"github.com/martinshaw/laravel-go-admin/inspect"
)

type Post struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Body        *string    `json:"body"`
	Featured    bool       `json:"featured"`
	Votes       int64      `json:"votes"`
	Email       string     `json:"email"`
	PublishedAt *time.Time `json:"published_at"`
	Password    string     `json:"-"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func TestFieldsFromValueMapsModelAttributes(t *testing.T) {
	fields := inspect.FieldsFromValue(Post{})
	got := map[string]inspect.Kind{}
	for _, f := range fields {
		got[f.Column] = f.Kind
	}
	want := map[string]inspect.Kind{
		"title":        inspect.KindText,
		"body":         inspect.KindTextarea,
		"featured":     inspect.KindToggle,
		"votes":        inspect.KindInteger,
		"email":        inspect.KindEmail,
		"published_at": inspect.KindDate,
	}
	for col, kind := range want {
		if got[col] != kind {
			t.Errorf("%s: got %s want %s", col, got[col], kind)
		}
	}
	if _, ok := got["id"]; ok {
		t.Fatal("id should be skipped")
	}
	if _, ok := got["password"]; ok {
		t.Fatal("password json-hidden should be skipped")
	}
}

func TestFieldsFromASTMatchesStruct(t *testing.T) {
	src := `package models
type Post struct {
	ID int64 ` + "`json:\"id\"`" + `
	Title string ` + "`json:\"title\"`" + `
	Body *string ` + "`json:\"body\"`" + `
	Featured bool ` + "`json:\"featured\"`" + `
}`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "post.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	gen := file.Decls[0].(*ast.GenDecl)
	spec := gen.Specs[0].(*ast.TypeSpec)
	fields := inspect.FieldsFromAST(spec)
	if len(fields) != 3 {
		t.Fatalf("got %d fields: %+v", len(fields), fields)
	}
}

func TestTableNamePluralSnake(t *testing.T) {
	if got := inspect.TableName(Post{}); got != "posts" {
		t.Fatalf("got %s", got)
	}
}
