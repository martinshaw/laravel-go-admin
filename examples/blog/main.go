package main

import (
	"context"
	"fmt"
	"os"

	"go.laravel.com/console"
)

func main() {
	if err := os.MkdirAll("storage", 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	app, err := newApp()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer app.Close()
	ctx := app.Context(context.Background())
	out := console.New(os.Stdin, os.Stdout, os.Stderr)
	if err := app.Call(ctx, out, "migrate", "--force"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := seed(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Fprintln(os.Stderr, "Admin: http://127.0.0.1:8000/admin  (ada@example.com / password)")
	if err := app.Run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
