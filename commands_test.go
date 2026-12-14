package admin_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martinshaw/laravel-go-admin/inspect"
)

func TestScaffoldedFormMatchesModelFields(t *testing.T) {
	dir := t.TempDir()
	modelsDir := filepath.Join(dir, "models")
	if err := os.MkdirAll(modelsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	src := `package models

type Article struct {
	ID int64 ` + "`json:\"id\"`" + `
	Title string ` + "`json:\"title\"`" + `
	Body *string ` + "`json:\"body\"`" + `
	Published bool ` + "`json:\"published\"`" + `
	CreatedAt struct{} ` + "`json:\"created_at\"`" + `
}
`
	if err := os.WriteFile(filepath.Join(modelsDir, "article.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(cwd) })

	client := newTestApp(t, false, false)
	client.Command("make:admin-resource Article --no-policy --panel=admin").AssertSuccessful()

	form, err := os.ReadFile(filepath.Join(dir, "admin", "resources", "articles", "form.go"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(form)
	for _, needle := range []string{
		`forms.TextInput("title").Require()`,
		`forms.Textarea("body")`,
		`forms.Toggle("published")`,
	} {
		if !strings.Contains(got, needle) {
			t.Errorf("form.go missing %s\n%s", needle, got)
		}
	}
	table, err := os.ReadFile(filepath.Join(dir, "admin", "resources", "articles", "table.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(table), `tables.Text("title")`) {
		t.Errorf("table.go: %s", table)
	}
	_ = inspect.KindText
}
