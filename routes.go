package admin

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/routing"
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

func (p *Package) registerRoutes(route *routing.Router) {
	for _, panel := range p.cfg.Panels {
		panel := panel
		group := route.Prefix(panel.path).Name("admin." + panel.id + ".")
		group.Middleware(panelContext{panel: panel, pkg: p}).Group(func(route *routing.Router) {
			route.Get("/login", p.showLogin).Name("login")
			route.Post("/login", p.submitLogin)
			route.Post("/logout", p.logout).Name("logout")

			authed := route.Middleware(requirePanelAccess{panel: panel, pkg: p})
			authed.Get("/", p.shell).Name("home")
			authed.Get("/api/bootstrap", p.bootstrap)
			authed.Get("/api/{resource}", p.listRecords)
			authed.Get("/api/{resource}/schema", p.formSchema)
			authed.Post("/api/{resource}", p.storeRecord)
			authed.Get("/api/{resource}/records/{id}", p.showRecord)
			authed.Put("/api/{resource}/records/{id}", p.updateRecord)
			authed.Patch("/api/{resource}/records/{id}", p.updateRecord)
			authed.Delete("/api/{resource}/records/{id}", p.destroyRecord)
			authed.Post("/api/{resource}/records/{id}/actions/{action}", p.runAction)
			authed.Get("/{path...}", p.shell)
		})
	}
}

type panelContext struct {
	panel *Panel
	pkg   *Package
}

func (m panelContext) Handle(r *web.Request, next web.Next) *web.Response {
	r = r.WithContext(withPanel(r, m.panel))
	return next(r)
}

type requirePanelAccess struct {
	panel *Panel
	pkg   *Package
}

func (m requirePanelAccess) Handle(r *web.Request, next web.Next) *web.Response {
	if auth.ID(r) == "" {
		if wantsJSON(r) {
			return web.Fail(auth.ErrUnauthenticated)
		}
		return web.Redirect(m.pkg.loginURL(r, m.panel))
	}
	if m.panel.canAccess != nil && !m.panel.canAccess(r) {
		return web.Abort(403)
	}
	return next(r)
}

func wantsJSON(r *web.Request) bool {
	if r.ExpectsJSON() || r.IsJSON() {
		return true
	}
	return strings.Contains(r.URL.Path, "/api/")
}

func (p *Package) loginURL(r *web.Request, panel *Panel) string {
	if p.useHostLogin(r, panel) {
		name := panel.auth.LoginRoute
		if name == "" {
			name = "login"
		}
		if urls.Has(r, name) {
			if link, err := urls.Route(r, name); err == nil {
				return link
			}
		}
	}
	return panel.path + "/login"
}

func (p *Package) useHostLogin(r *web.Request, panel *Panel) bool {
	if panel.auth.UseHostLogin != nil {
		return *panel.auth.UseHostLogin
	}
	name := panel.auth.LoginRoute
	if name == "" {
		name = "login"
	}
	return urls.Has(r, name)
}
