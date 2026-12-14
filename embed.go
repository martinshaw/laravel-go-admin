package admin

import "embed"

//go:embed views
var viewsFS embed.FS

//go:embed ui/dist
var distFS embed.FS
