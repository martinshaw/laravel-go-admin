# Commands

Registered on the host app:

| Command | Purpose |
| --- | --- |
| `make:admin-panel {id}` | Writes `admin/{id}_panel.go` |
| `make:admin-resource {name}` | Writes resource, form, and table from a model |
| `make:admin-policy {name}` | Writes a policy stub |

`make:admin-resource` always prepopulates form and table fields from the model struct. Interactive: choose model (`models/*.go`) and panel. Flags: `--panel`, `--model`, `--policy`, `--no-policy`, `--force`. Use `-n` for unattended runs.
