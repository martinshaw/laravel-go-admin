package admin

import "go.laravel.com/web"

// MutateDataBeforeCreate optionally rewrites create form data after validation,
// before the model is filled. Return the map that should populate the model.
type MutateDataBeforeCreate interface {
	MutateDataBeforeCreate(r *web.Request, data map[string]any) (map[string]any, error)
}

// MutateDataBeforeSave optionally rewrites update form data after validation,
// before the model is filled. record is the existing model instance.
type MutateDataBeforeSave interface {
	MutateDataBeforeSave(r *web.Request, data map[string]any, record any) (map[string]any, error)
}

// BeforeCreate runs after the model is filled, before insert.
type BeforeCreate interface {
	BeforeCreate(r *web.Request, record any) error
}

// AfterCreate runs after a successful insert and reload.
type AfterCreate interface {
	AfterCreate(r *web.Request, record any) error
}

// BeforeSave runs on create and update after fill, before persist.
type BeforeSave interface {
	BeforeSave(r *web.Request, record any) error
}

// AfterSave runs on create and update after persist.
type AfterSave interface {
	AfterSave(r *web.Request, record any) error
}

// BeforeDelete runs before a record is deleted.
type BeforeDelete interface {
	BeforeDelete(r *web.Request, record any) error
}

// AfterDelete runs after a record is deleted. record is the instance loaded before delete.
type AfterDelete interface {
	AfterDelete(r *web.Request, record any) error
}

func (b boundResource) mutateBeforeCreate(r *web.Request, data map[string]any) (map[string]any, error) {
	if m, ok := b.raw.(MutateDataBeforeCreate); ok {
		return m.MutateDataBeforeCreate(r, data)
	}
	return data, nil
}

func (b boundResource) mutateBeforeSave(r *web.Request, data map[string]any, record any) (map[string]any, error) {
	if m, ok := b.raw.(MutateDataBeforeSave); ok {
		return m.MutateDataBeforeSave(r, data, record)
	}
	return data, nil
}

func (b boundResource) beforeCreate(r *web.Request, record any) error {
	if m, ok := b.raw.(BeforeCreate); ok {
		return m.BeforeCreate(r, record)
	}
	return nil
}

func (b boundResource) afterCreate(r *web.Request, record any) error {
	if m, ok := b.raw.(AfterCreate); ok {
		return m.AfterCreate(r, record)
	}
	return nil
}

func (b boundResource) beforeSave(r *web.Request, record any) error {
	if m, ok := b.raw.(BeforeSave); ok {
		return m.BeforeSave(r, record)
	}
	return nil
}

func (b boundResource) afterSave(r *web.Request, record any) error {
	if m, ok := b.raw.(AfterSave); ok {
		return m.AfterSave(r, record)
	}
	return nil
}

func (b boundResource) beforeDelete(r *web.Request, record any) error {
	if m, ok := b.raw.(BeforeDelete); ok {
		return m.BeforeDelete(r, record)
	}
	return nil
}

func (b boundResource) afterDelete(r *web.Request, record any) error {
	if m, ok := b.raw.(AfterDelete); ok {
		return m.AfterDelete(r, record)
	}
	return nil
}
