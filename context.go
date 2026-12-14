package admin

import (
	"context"
)

type panelCtxKey struct{}
type resourceCtxKey struct{}

func withPanel(ctx context.Context, p *Panel) context.Context {
	return context.WithValue(ctx, panelCtxKey{}, p)
}

func panelFrom(ctx context.Context) *Panel {
	p, _ := ctx.Value(panelCtxKey{}).(*Panel)
	return p
}

func withResource(ctx context.Context, b boundResource) context.Context {
	return context.WithValue(ctx, resourceCtxKey{}, b)
}

func resourceFrom(ctx context.Context) (boundResource, bool) {
	b, ok := ctx.Value(resourceCtxKey{}).(boundResource)
	return b, ok
}
