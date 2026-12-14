package admin

import (
	"context"
	"fmt"
	"io/fs"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
)

// Package is the Laravel Go admin panel builder.
type Package struct {
	configure []func(*Config)
	cfg       Config
}

// New returns the package. Each configure function changes settings after defaults.
func New(configure ...func(*Config)) *Package {
	return &Package{configure: configure}
}

// From returns the Package installed on ctx's application.
func From(ctx context.Context) *Package {
	return laravel.ServicesOf[*Package](ctx)
}

// Config returns the resolved configuration.
func (p *Package) Config() Config { return p.cfg }

// Register installs the package in an application.
func (p *Package) Register(app *laravel.Registrar) error {
	cfg := defaultConfig()
	for _, change := range p.configure {
		change(&cfg)
	}
	if len(cfg.Panels) == 0 {
		cfg.Panels = []*Panel{NewPanel("admin")}
	}
	ids := map[string]bool{}
	paths := map[string]bool{}
	for _, panel := range cfg.Panels {
		if panel == nil {
			return fmt.Errorf("admin: nil panel")
		}
		if ids[panel.id] {
			return fmt.Errorf("admin: duplicate panel id %q", panel.id)
		}
		ids[panel.id] = true
		if paths[panel.path] {
			return fmt.Errorf("admin: duplicate panel path %q", panel.path)
		}
		paths[panel.path] = true
		slugs := map[string]bool{}
		for _, res := range panel.resources {
			b := boundResource{raw: res, panel: panel}
			slug := b.slug()
			if slugs[slug] {
				return fmt.Errorf("admin: duplicate resource %q on panel %q", slug, panel.id)
			}
			slugs[slug] = true
			if res.Model() == nil {
				return fmt.Errorf("admin: resource %q has a nil Model", slug)
			}
		}
	}
	p.cfg = cfg

	app.Services(p)
	app.Commands(
		&MakePanel{},
		&MakeResource{},
		&MakePolicy{},
	)

	viewFS, err := fs.Sub(viewsFS, "views")
	if err != nil {
		return err
	}
	app.Views("admin", viewFS)

	assetFS, err := fs.Sub(distFS, "ui/dist")
	if err != nil {
		return err
	}
	app.Assets("admin", assetFS)

	app.Web(func(route *routing.Router, _ *config.Config) {
		p.registerRoutes(route)
	})
	return nil
}
