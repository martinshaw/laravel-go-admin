package admin

import (
	"strings"

	"go.laravel.com/web"
)

// Form display modes for create/edit relative to the resource table.
const (
	FormPane = "pane" // right-hand pane beside the table (default)
	FormPage = "page" // dedicated create/edit page
)

// Panel is an isolated admin UI with its own path, resources, and access policy.
type Panel struct {
	id          string
	path        string
	brand       string
	formDisplay string
	canAccess   func(r *web.Request) bool
	resources   []Resource
	auth        Auth
}

// Auth configures how a panel signs users in.
type Auth struct {
	// UseHostLogin is nil for auto (named "login" route), or an explicit override.
	UseHostLogin      *bool
	LoginRoute        string
	AuthenticateUsing func(r *web.Request, login, password string) error
}

// NewPanel starts a panel named id.
func NewPanel(id string) *Panel {
	id = strings.TrimSpace(id)
	if id == "" {
		id = "admin"
	}
	return &Panel{
		id:          id,
		path:        "/" + id,
		brand:       strings.ToUpper(id[:1]) + id[1:],
		formDisplay: FormPane,
	}
}

func (p *Panel) Path(path string) *Panel {
	if path == "" {
		return p
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	p.path = strings.TrimSuffix(path, "/")
	if p.path == "" {
		p.path = "/"
	}
	return p
}

func (p *Panel) BrandName(name string) *Panel {
	p.brand = name
	return p
}

// FormDisplay sets whether create/edit opens in a right-hand pane (default)
// or a dedicated page. Use FormPane or FormPage.
func (p *Panel) FormDisplay(mode string) *Panel {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case FormPage:
		p.formDisplay = FormPage
	default:
		p.formDisplay = FormPane
	}
	return p
}

func (p *Panel) CanAccess(fn func(r *web.Request) bool) *Panel {
	p.canAccess = fn
	return p
}

func (p *Panel) Resources(resources ...Resource) *Panel {
	p.resources = append(p.resources, resources...)
	return p
}

func (p *Panel) Auth(auth Auth) *Panel {
	p.auth = auth
	return p
}

func (p *Panel) ID() string        { return p.id }
func (p *Panel) PathValue() string { return p.path }
func (p *Panel) Brand() string     { return p.brand }

func (p *Panel) resource(slug string) (boundResource, bool) {
	for _, r := range p.resources {
		b := boundResource{raw: r, panel: p}
		if b.slug() == slug {
			return b, true
		}
	}
	return boundResource{}, false
}

// Bool is a helper for Auth.UseHostLogin.
func Bool(v bool) *bool { return &v }
