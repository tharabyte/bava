# Rules index

Before editing, read every rule file whose globs cover the paths in scope, then
`grep -rin '<keyword>' .ai/rules` for what a path match misses.
A new rule is durable, non-obvious and scoped: register it here, a heading and a few short lines.

| Rule file | Globs |
|---|---|
| `d2.md` | `internal/render/**`, `internal/layout/**`, `frontend/src/settings/layout-engine.ts` |
| `wails.md` | `main.go`, `main_release.go`, `internal/app/**`, `internal/pdfprint/**`, `build/**` |
| `design-system.md` | `frontend/src/components/**`, `frontend/src/styles/**`, `frontend/src/i18n/**`, `frontend/src/ai/*.svelte`, `frontend/src/settings/*.svelte`, `frontend/src/brand/**`, `designs/**` |
| `canvas.md` | `frontend/src/canvas/**`, `frontend/src/shell/**`, `frontend/src/App.svelte`, `frontend/src/main.ts` |
| `editors.md` | `frontend/src/editor/**`, `frontend/src/docs/**`, `frontend/src/shell/**`, `frontend/src/App.svelte` |
| `file-format.md` | `internal/store/**`, `internal/format/**`, `internal/space/**`, `internal/config/**`, `internal/icons/**`, `frontend/src/settings/settings.svelte.ts`, `frontend/src/settings/limits*.ts`, `docs/file-format.md` |
| `ipc.md` | `internal/app/bindings*.go`, `internal/app/agent*.go`, `internal/app/space*.go`, `internal/app/file*.go`, `internal/app/export*.go`, `internal/app/menu*.go`, `internal/app/access*.go`, `internal/app/import*.go`, `internal/app/runs*.go`, `internal/app/chat*.go`, `internal/app/ai_model*.go`, `internal/app/keys*.go`, `internal/app/icon_library*.go`, `internal/access/**`, `internal/web/**`, `internal/export/**`, `internal/icons/**`, `frontend/src/ipc/**`, `frontend/src/files/**`, `frontend/src/shell/commands*.ts` |
| `testing.md` | `**/*_test.go`, `testdata/**`, `tests/**`, `frontend/tests/**`, `internal/e2e/**`, `frontend/src/e2e/**`, `**/*.test.ts`, `internal/testutil/**`, `frontend/src/test/**`, `frontend/src/test-setup.ts`, `frontend/src/docs/test-editor.ts`, `**/__fixtures__/**`, `main_e2e.go`, `frontend/tooling/**`, `.github/**` |
| `ai.md` | `internal/model/**`, `internal/chat/**`, `internal/agent/**`, `internal/secrets/**`, `internal/app/ai_model*.go`, `internal/app/chat*.go`, `internal/app/keys*.go`, `internal/app/agent*.go`, `frontend/src/ai/**`, `frontend/src/settings/local-model*.ts`, `frontend/src/settings/online-models*.ts`, `frontend/src/settings/AISection.svelte` |
| `logging.md` | `internal/logs/**`, `internal/app/log*.go`, `internal/app/recover*.go`, `internal/app/privacy*_test.go`, `main.go`, `frontend/src/ipc/log*.ts`, `frontend/src/shell/errors*` |
