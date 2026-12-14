package admin

import (
	"net/http"
	"sort"

	"github.com/martinshaw/laravel-go-admin/tables"
	"go.laravel.com/auth"
	"go.laravel.com/web"
)

type shellData struct {
	Brand     string
	Base      string
	Panel     string
	Guest     bool
	LoginPath string
}

func (p *Package) shell(r *web.Request) *web.Response {
	panel := panelFrom(r)
	return web.View("admin::app", shellData{
		Brand:     panel.brand,
		Base:      panel.path,
		Panel:     panel.id,
		Guest:     auth.ID(r) == "",
		LoginPath: p.loginURL(r, panel),
	})
}

func (p *Package) showLogin(r *web.Request) *web.Response {
	panel := panelFrom(r)
	if auth.ID(r) != "" {
		return web.Redirect(panel.path)
	}
	if p.useHostLogin(r, panel) {
		return web.Redirect(p.loginURL(r, panel))
	}
	return p.shell(r)
}

type loginBody struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (p *Package) submitLogin(r *web.Request) *web.Response {
	panel := panelFrom(r)
	form, err := r.Bind[loginBody]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Email == "" || form.Password == "" {
		return web.JSON(map[string]any{"message": "These credentials do not match our records."}).WithStatus(http.StatusUnprocessableEntity)
	}
	if panel.auth.AuthenticateUsing != nil {
		if err := panel.auth.AuthenticateUsing(r, form.Email, form.Password); err != nil {
			return web.JSON(map[string]any{"message": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
		}
	} else if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		return web.JSON(map[string]any{"message": "These credentials do not match our records."}).WithStatus(http.StatusUnprocessableEntity)
	}
	if wantsJSON(r) {
		return web.JSON(map[string]any{"redirect": panel.path})
	}
	return web.Redirect(panel.path)
}

func (p *Package) logout(r *web.Request) *web.Response {
	panel := panelFrom(r)
	_ = auth.Logout(r)
	if wantsJSON(r) {
		return web.JSON(map[string]any{"redirect": p.loginURL(r, panel)})
	}
	return web.Redirect(p.loginURL(r, panel))
}

func (p *Package) bootstrap(r *web.Request) *web.Response {
	panel := panelFrom(r)
	type navItem struct {
		Slug  string `json:"slug"`
		Label string `json:"label"`
		Icon  string `json:"icon"`
		Sort  int    `json:"sort"`
	}
	var nav []navItem
	for _, res := range panel.resources {
		b := boundResource{raw: res, panel: panel}
		if err := b.policy().checkViewAny(r); err != nil {
			continue
		}
		nav = append(nav, navItem{
			Slug:  b.slug(),
			Label: b.navLabel(),
			Icon:  b.navIcon(),
			Sort:  b.navSort(),
		})
	}
	sort.SliceStable(nav, func(i, j int) bool { return nav[i].Sort < nav[j].Sort })
	user := map[string]any{"id": auth.ID(r)}
	formDisplay := panel.formDisplay
	if formDisplay == "" {
		formDisplay = FormPane
	}
	return web.JSON(map[string]any{
		"panel": map[string]any{
			"id":          panel.id,
			"path":        panel.path,
			"brand":       panel.brand,
			"formDisplay": formDisplay,
		},
		"nav":  nav,
		"user": user,
	})
}

func (p *Package) bindResource(r *web.Request) (boundResource, *web.Response) {
	panel := panelFrom(r)
	slug := r.PathValue("resource")
	b, ok := panel.resource(slug)
	if !ok {
		return boundResource{}, web.Abort(http.StatusNotFound)
	}
	return b, nil
}

func (p *Package) listRecords(r *web.Request) *web.Response {
	b, fail := p.bindResource(r)
	if fail != nil {
		return fail
	}
	if err := b.policy().checkViewAny(r); err != nil {
		return web.Fail(err)
	}
	page, err := b.list(r)
	if err != nil {
		return web.Fail(err)
	}
	page["meta"] = map[string]any{
		"slug":             b.slug(),
		"label":            b.plural(),
		"modelLabel":       b.label(),
		"modelLabelPlural": b.plural(),
		"createLabel":      b.createButtonLabel(),
		"table":            b.table(),
		"actions":          b.actionSchemas(),
		"can":              map[string]bool{"create": b.policy().checkCreate(r) == nil},
		"title":            b.titleAttr(),
		"formDisplay":      b.formDisplay(),
	}
	return web.JSON(page)
}

func (p *Package) formSchema(r *web.Request) *web.Response {
	b, fail := p.bindResource(r)
	if fail != nil {
		return fail
	}
	op := r.URL.Query().Get("operation")
	if op == "" {
		op = "create"
	}
	id := r.URL.Query().Get("id")
	var (
		raw    any
		record any
	)
	if id != "" {
		rec, err := b.find(r, id)
		if err != nil {
			return web.Fail(err)
		}
		if err := b.policy().checkView(r, rec); err != nil {
			return web.Fail(err)
		}
		raw = rec
		record = recordMap(rec)
		if op == "create" {
			op = "edit"
		}
	} else if err := b.policy().checkCreate(r); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"fields":           b.form().Visible(op),
		"record":           record,
		"slug":             b.slug(),
		"label":            b.label(),
		"modelLabel":       b.label(),
		"modelLabelPlural": b.plural(),
		"createLabel":      b.createButtonLabel(),
		"heading":          b.formHeading(op, raw),
	})
}

func (p *Package) storeRecord(r *web.Request) *web.Response {
	b, fail := p.bindResource(r)
	if fail != nil {
		return fail
	}
	if err := b.policy().checkCreate(r); err != nil {
		return web.Fail(err)
	}
	values, err := bindValues(r)
	if err != nil {
		return web.Fail(err)
	}
	clean, err := b.validate(r, values, "create", "")
	if err != nil {
		return web.Fail(err)
	}
	clean, err = b.mutateBeforeCreate(r, clean)
	if err != nil {
		return web.Fail(err)
	}
	rec, err := b.create(r, clean)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(recordMap(rec))
}

func (p *Package) showRecord(r *web.Request) *web.Response {
	b, fail := p.bindResource(r)
	if fail != nil {
		return fail
	}
	rec, err := b.find(r, r.PathValue("id"))
	if err != nil {
		return web.Fail(err)
	}
	if err := b.policy().checkView(r, rec); err != nil {
		return web.Fail(err)
	}
	return web.JSON(recordMap(rec))
}

func (p *Package) updateRecord(r *web.Request) *web.Response {
	b, fail := p.bindResource(r)
	if fail != nil {
		return fail
	}
	id := r.PathValue("id")
	rec, err := b.find(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if err := b.policy().checkUpdate(r, rec); err != nil {
		return web.Fail(err)
	}
	values, err := bindValues(r)
	if err != nil {
		return web.Fail(err)
	}
	clean, err := b.validate(r, values, "edit", id)
	if err != nil {
		return web.Fail(err)
	}
	clean, err = b.mutateBeforeSave(r, clean, rec)
	if err != nil {
		return web.Fail(err)
	}
	updated, err := b.update(r, id, clean)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(recordMap(updated))
}

func (p *Package) destroyRecord(r *web.Request) *web.Response {
	b, fail := p.bindResource(r)
	if fail != nil {
		return fail
	}
	id := r.PathValue("id")
	rec, err := b.find(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if err := b.policy().checkDelete(r, rec); err != nil {
		return web.Fail(err)
	}
	if err := b.delete(r, id); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func (p *Package) runAction(r *web.Request) *web.Response {
	b, fail := p.bindResource(r)
	if fail != nil {
		return fail
	}
	id := r.PathValue("id")
	name := r.PathValue("action")
	action, ok := b.findAction(name)
	if !ok {
		return web.Abort(404)
	}
	if action.IsBuiltin() {
		return web.JSON(map[string]any{"message": "Built-in actions are handled by the client."}).
			WithStatus(http.StatusBadRequest)
	}
	if action.Handler() == nil {
		return web.JSON(map[string]any{"message": "Action has no handler."}).
			WithStatus(http.StatusBadRequest)
	}
	rec, err := b.find(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if authz := action.Authorizer(); authz != nil {
		if err := authz(r, rec); err != nil {
			return web.Fail(err)
		}
	} else if err := b.policy().checkUpdate(r, rec); err != nil {
		return web.Fail(err)
	}
	result, err := action.Handler()(tables.ActionContext{Request: r, Record: rec})
	if err != nil {
		return web.Fail(err)
	}
	if result == nil {
		return web.NoContent()
	}
	return web.JSON(result)
}

func bindValues(r *web.Request) (map[string]any, error) {
	values, err := r.Bind[map[string]any]()
	if err != nil {
		return nil, err
	}
	if values == nil {
		values = map[string]any{}
	}
	return values, nil
}
