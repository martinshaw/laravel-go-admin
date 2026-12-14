package admin

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/str"

	"github.com/martinshaw/laravel-go-admin/inspect"
)

type MakePanel struct {
	path  string
	brand string
	force bool
}

func (*MakePanel) Name() string        { return "make:admin-panel" }
func (*MakePanel) Description() string { return "Create an admin panel" }
func (c *MakePanel) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "id", Description: "The panel id (for example admin or app)"}}
}
func (c *MakePanel) Flags(flags *flag.FlagSet) {
	flags.StringVar(&c.path, "path", "", "URL path (default /{id})")
	flags.StringVar(&c.brand, "brand", "", "Brand name")
	flags.BoolVar(&c.force, "force", false, "Overwrite the panel file")
}
func (c *MakePanel) Run(ctx context.Context, cons *console.Console) error {
	id := firstArg(cons)
	if id == "" {
		var err error
		id, err = cons.Ask(ctx, "Panel id?", console.Required(), console.Default("admin"))
		if err != nil {
			return err
		}
	}
	id = str.Snake(strings.TrimSpace(id))
	id = strings.ReplaceAll(id, "_", "-")
	if c.path == "" {
		c.path = "/" + strings.TrimPrefix(id, "/")
	}
	if c.brand == "" {
		c.brand = str.Headline(strings.ReplaceAll(id, "-", " "))
	}
	ident := exportedIdent(id) + "Panel"
	body := fmt.Sprintf(`package admin

import "github.com/martinshaw/laravel-go-admin"

func %s() *admin.Panel {
	return admin.NewPanel(%q).
		Path(%q).
		BrandName(%q)
}
`, ident, id, c.path, c.brand)
	path := filepath.Join("admin", id+"_panel.go")
	if err := writeFile(path, body, c.force); err != nil {
		return err
	}
	cons.Successf("Panel written to %s. Register %s() in admin.New cfg.Panels.", path, ident)
	return nil
}

type MakeResource struct {
	panel    string
	model    string
	policy   bool
	noPolicy bool
	force    bool
}

func (*MakeResource) Name() string        { return "make:admin-resource" }
func (*MakeResource) Description() string { return "Create a resource from a model" }
func (c *MakeResource) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "name", Description: "The model or resource name (for example Post)"}}
}
func (c *MakeResource) Flags(flags *flag.FlagSet) {
	flags.StringVar(&c.panel, "panel", "", "Panel id")
	flags.StringVar(&c.model, "model", "", "Model type name")
	flags.BoolVar(&c.policy, "policy", false, "Always write a policy")
	flags.BoolVar(&c.noPolicy, "no-policy", false, "Skip writing a policy")
	flags.BoolVar(&c.force, "force", false, "Overwrite existing files")
}
func (c *MakeResource) Run(ctx context.Context, cons *console.Console) error {
	name := firstArg(cons)
	models, err := discoverModels("models")
	if err != nil {
		return err
	}
	if c.model == "" {
		c.model = name
	}
	if c.model == "" {
		if len(models) == 0 {
			return fmt.Errorf("admin: no models found in models/")
		}
		choices := make([]string, 0, len(models))
		for _, m := range models {
			choices = append(choices, m.Name)
		}
		c.model, err = cons.Choice(ctx, "Which model?", choices, console.Searchable(), console.Required())
		if err != nil {
			return err
		}
	}
	mod, ok := models[c.model]
	if !ok {
		for n, m := range models {
			if strings.EqualFold(n, c.model) {
				mod = m
				ok = true
				break
			}
		}
	}
	if !ok {
		return fmt.Errorf("admin: model %s not found in models/", c.model)
	}
	if c.panel == "" {
		panels, _ := discoverPanels("admin")
		switch len(panels) {
		case 0:
			c.panel = "admin"
		case 1:
			c.panel = panels[0]
		default:
			c.panel, err = cons.Choice(ctx, "Which panel?", panels, console.Required())
			if err != nil {
				return err
			}
		}
	}
	writePolicy := !c.noPolicy
	if !c.policy && !c.noPolicy {
		writePolicy, err = cons.Confirm(ctx, "Create a policy?", true)
		if err != nil {
			return err
		}
	}
	if c.policy {
		writePolicy = true
	}

	slug := str.Plural(str.Snake(mod.Name))
	dir := filepath.Join("admin", "resources", slug)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	fields := inspect.FieldsFromAST(mod.Spec)
	typeName := mod.Name + "Resource"
	if err := writeFile(filepath.Join(dir, "resource.go"), resourceFile(typeName, mod.Name, slug, writePolicy), c.force); err != nil {
		return err
	}
	if err := writeFile(filepath.Join(dir, "form.go"), formFile(typeName, fields), c.force); err != nil {
		return err
	}
	if err := writeFile(filepath.Join(dir, "table.go"), tableFile(typeName, fields), c.force); err != nil {
		return err
	}
	if writePolicy {
		if err := writeFile(filepath.Join(dir, "policy.go"), policyFile(typeName), c.force); err != nil {
			return err
		}
	}
	cons.Successf("Resource written under %s. Add %s{} to panel %s Resources().", dir, typeName, c.panel)
	return nil
}

type MakePolicy struct {
	panel string
	force bool
}

func (*MakePolicy) Name() string        { return "make:admin-policy" }
func (*MakePolicy) Description() string { return "Create a resource policy" }
func (c *MakePolicy) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "name", Description: "The model or resource name"}}
}
func (c *MakePolicy) Flags(flags *flag.FlagSet) {
	flags.StringVar(&c.panel, "panel", "", "Panel id")
	flags.BoolVar(&c.force, "force", false, "Overwrite the policy file")
}
func (c *MakePolicy) Run(ctx context.Context, cons *console.Console) error {
	name := firstArg(cons)
	if name == "" {
		var err error
		name, err = cons.Ask(ctx, "Model name?", console.Required())
		if err != nil {
			return err
		}
	}
	slug := str.Plural(str.Snake(strings.TrimSuffix(name, "Resource")))
	typeName := strings.TrimSuffix(name, "Resource") + "Resource"
	if !strings.HasSuffix(typeName, "Resource") {
		typeName += "Resource"
	}
	if strings.HasSuffix(name, "Resource") {
		typeName = name
		base := strings.TrimSuffix(name, "Resource")
		slug = str.Plural(str.Snake(base))
	} else {
		typeName = name + "Resource"
		slug = str.Plural(str.Snake(name))
	}
	dir := filepath.Join("admin", "resources", slug)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := writeFile(filepath.Join(dir, "policy.go"), policyFile(typeName), c.force); err != nil {
		return err
	}
	cons.Successf("Policy written to %s.", filepath.Join(dir, "policy.go"))
	return nil
}

func firstArg(c *console.Console) string {
	if len(c.Args) == 0 {
		return ""
	}
	return c.Args[0]
}

func exportedIdent(id string) string {
	parts := strings.FieldsFunc(id, func(r rune) bool { return r == '-' || r == '_' || r == ' ' })
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		b.WriteString(str.Headline(p))
	}
	s := strings.ReplaceAll(b.String(), " ", "")
	if s == "" {
		return "Admin"
	}
	return s
}

func writeFile(path, body string, force bool) error {
	if !force {
		if _, err := os.Stat(path); err == nil {
			return fmt.Errorf("admin: %s already exists (use --force)", path)
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(body), 0o644)
}

type modelInfo struct {
	Name string
	Spec *ast.TypeSpec
}

func discoverModels(dir string) (map[string]modelInfo, error) {
	out := map[string]modelInfo{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return out, nil
		}
		return nil, err
	}
	fset := token.NewFileSet()
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		file, err := parser.ParseFile(fset, e.Name(), src, 0)
		if err != nil {
			continue
		}
		for _, d := range file.Decls {
			gen, ok := d.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				if _, ok := ts.Type.(*ast.StructType); ok && ts.Name.IsExported() {
					out[ts.Name.Name] = modelInfo{Name: ts.Name.Name, Spec: ts}
				}
			}
		}
	}
	return out, nil
}

func discoverPanels(dir string) ([]string, error) {
	var ids []string
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		name := e.Name()
		if strings.HasSuffix(name, "_panel.go") {
			ids = append(ids, strings.TrimSuffix(name, "_panel.go"))
		}
	}
	return ids, nil
}

func resourceFile(typeName, model, slug string, policy bool) string {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, `package %s

import (
	"github.com/martinshaw/laravel-go-admin"
	"github.com/martinshaw/laravel-go-admin/forms"
	"github.com/martinshaw/laravel-go-admin/tables"

	"app/models"
)

type %s struct{}

func (%s) Slug() string { return %q }

func (%s) Model() any { return models.%s{} }

func (%s) Form() forms.Schema { return formSchema() }

func (%s) Table() tables.Schema { return tableSchema() }
`, slug, typeName, typeName, slug, typeName, model, typeName, typeName)
	if policy {
		fmt.Fprintf(&buf, "\nfunc (%s) Policy() admin.Policy { return resourcePolicy() }\n", typeName)
	}
	return buf.String()
}

func formFile(typeName string, fields []inspect.Field) string {
	var buf bytes.Buffer
	buf.WriteString("package " + packageOf(typeName) + "\n\n")
	buf.WriteString("import \"github.com/martinshaw/laravel-go-admin/forms\"\n\n")
	buf.WriteString("func formSchema() forms.Schema {\n\treturn forms.New(\n")
	for _, f := range fields {
		buf.WriteString("\t\t" + formCall(f) + ",\n")
	}
	buf.WriteString("\t)\n}\n")
	return buf.String()
}

func packageOf(typeName string) string {
	return str.Plural(str.Snake(strings.TrimSuffix(typeName, "Resource")))
}

func formCall(f inspect.Field) string {
	req := ""
	if f.Required && f.Kind != inspect.KindPassword && f.Kind != inspect.KindToggle {
		req = ".Require()"
	}
	switch f.Kind {
	case inspect.KindEmail:
		return fmt.Sprintf("forms.TextInput(%q).Email()%s", f.Column, req)
	case inspect.KindPassword:
		return fmt.Sprintf("forms.TextInput(%q).Password().HideOn(\"edit\")", f.Column)
	case inspect.KindURL:
		return fmt.Sprintf("forms.TextInput(%q).URL()%s", f.Column, req)
	case inspect.KindInteger:
		return fmt.Sprintf("forms.TextInput(%q).Integer()%s", f.Column, req)
	case inspect.KindNumeric:
		return fmt.Sprintf("forms.TextInput(%q).Numeric()%s", f.Column, req)
	case inspect.KindTextarea:
		return fmt.Sprintf("forms.Textarea(%q)%s", f.Column, req)
	case inspect.KindToggle:
		return fmt.Sprintf("forms.Toggle(%q)", f.Column)
	case inspect.KindDate:
		return fmt.Sprintf("forms.DatePicker(%q)%s", f.Column, req)
	default:
		return fmt.Sprintf("forms.TextInput(%q)%s", f.Column, req)
	}
}

func tableFile(typeName string, fields []inspect.Field) string {
	pkg := packageOf(typeName)
	var buf bytes.Buffer
	buf.WriteString("package " + pkg + "\n\n")
	buf.WriteString("import \"github.com/martinshaw/laravel-go-admin/tables\"\n\n")
	buf.WriteString("func tableSchema() tables.Schema {\n\treturn tables.New(\n")
	buf.WriteString("\t\ttables.Text(\"id\").Sort(),\n")
	for _, f := range fields {
		if f.Kind == inspect.KindPassword {
			continue
		}
		switch f.Kind {
		case inspect.KindToggle:
			buf.WriteString(fmt.Sprintf("\t\ttables.Boolean(%q).Sort(),\n", f.Column))
		case inspect.KindTextarea:
			buf.WriteString(fmt.Sprintf("\t\ttables.Text(%q).Search(),\n", f.Column))
		case inspect.KindEmail, inspect.KindText:
			buf.WriteString(fmt.Sprintf("\t\ttables.Text(%q).Sort().Search(),\n", f.Column))
		default:
			buf.WriteString(fmt.Sprintf("\t\ttables.Text(%q).Sort(),\n", f.Column))
		}
	}
	buf.WriteString("\t)\n}\n")
	return buf.String()
}

func policyFile(typeName string) string {
	pkg := packageOf(typeName)
	return fmt.Sprintf(`package %s

import (
	"github.com/martinshaw/laravel-go-admin"
	"go.laravel.com/auth"
	"go.laravel.com/web"
)

func resourcePolicy() admin.Policy {
	return admin.Policy{
		ViewAny: func(r *web.Request) error { return auth.Allow(true) },
		View:    func(r *web.Request, record any) error { return auth.Allow(true) },
		Create:  func(r *web.Request) error { return auth.Allow(true) },
		Update:  func(r *web.Request, record any) error { return auth.Allow(true) },
		Delete:  func(r *web.Request, record any) error { return auth.Allow(true) },
	}
}
`, pkg)
}
