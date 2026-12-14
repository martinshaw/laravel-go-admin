package admin

import "go.laravel.com/web"

// Policy is resource authorization. A nil method allows the action.
type Policy struct {
	ViewAny func(r *web.Request) error
	View    func(r *web.Request, record any) error
	Create  func(r *web.Request) error
	Update  func(r *web.Request, record any) error
	Delete  func(r *web.Request, record any) error
}

func (p Policy) checkViewAny(r *web.Request) error {
	if p.ViewAny == nil {
		return nil
	}
	return p.ViewAny(r)
}

func (p Policy) checkView(r *web.Request, record any) error {
	if p.View == nil {
		return nil
	}
	return p.View(r, record)
}

func (p Policy) checkCreate(r *web.Request) error {
	if p.Create == nil {
		return nil
	}
	return p.Create(r)
}

func (p Policy) checkUpdate(r *web.Request, record any) error {
	if p.Update == nil {
		return nil
	}
	return p.Update(r, record)
}

func (p Policy) checkDelete(r *web.Request, record any) error {
	if p.Delete == nil {
		return nil
	}
	return p.Delete(r, record)
}
