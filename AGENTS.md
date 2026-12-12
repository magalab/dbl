# Repository guidance

## Go structure

- Keep the module root limited to `main.go`, which delegates startup to `internal/app`.
- Put the desktop workbench, UI, app-level state, and their focused tests in `internal/app`. Keep these cohesive files in the `app` package when they share the workbench state; split by responsibility rather than arbitrarily by line count.
- Put reusable database protocols, persistence, credentials, and safety boundaries in their matching `internal/` packages. Avoid importing the app UI package from these lower-level packages.
- Keep package-level helpers unexported unless another package needs them. Avoid adding dependencies between UI files through new global state.

## MyGo 1.0 UI and reactivity

- Use `app.updateUI(...)` for async UI callbacks and `app.sig*` / widget helpers in `internal/app/ui_signals.go` for persistent signal bindings.
- Do not call `app.refreshUI()` inside high-frequency `TextInput` `OnChange` handlers when inside a broad `ui.Dynamic`; instead bind a local signal and wrap only the dependent subtree in a local `ui.Dynamic` so keyboard focus is preserved.
- Whenever a new `queryWorkspace` field is bound via `app.sig*`, evict its pointer in `releaseWorkspaceSignals` so closing tabs does not leak signal entries.
- Always allocate `ui.ScrollState` with `ui.NewScrollState()`. When reading `c.Theme()` inside a `ui.Effect` that updates the theme, wrap the read in `ui.Untrack` and skip no-op writes to avoid reactive loops.

## Product behavior and safety

- Keep Chinese and English strings in the localization layer. Any new visible UI text must have both translations; `TestLocalizationCoverage` enforces this automatically.
- Use the shared icon helpers for icon-only actions and provide localized labels/tooltips for accessibility.
- Prefer shared icons for familiar, contextually clear actions and compact navigation. Give every icon-only control a localized accessible name and tooltip in Chinese and English, and make selected, toggled, and keyboard-focus states visible. Keep visible text for field labels, onboarding, consequential confirmations, and actions whose meaning would otherwise be unclear.
- Store API keys, database secrets, and TLS private material only through the credential vault (local encrypted vault by default, or `NewMigratingSystem` when the OS keychain option is enabled, with automatic local fallback/migration). Preferences may keep opaque credential references, never secret values. Keep the vault directory and key file restricted to the current OS user, and scrub secrets from error details.
- AI requests must remain opt-in: the Send action sends directly to the selected provider without a mandatory payload preview. Attach context only when explicitly selected, and never execute generated SQL or data changes automatically.
- Preserve read-only protections and explicit preview/confirmation flows for database mutations (including checking every statement in multi-statement SQL scripts).
- Keep SQLite builds pure Go (`CGO_ENABLED=0`); do not add a CGO-only SQLite dependency.

## Changes, releases, and verification

- Format Go changes with `gofmt`.
- Use `CGO_ENABLED=0 go build . ./internal/...`, `CGO_ENABLED=0 go vet . ./internal/...`, and `CGO_ENABLED=0 go test -count=1 ./internal/...` for repository checks (this avoids tripping on untracked local scratch directories like `tmp/`). Integration tests may require local database services.
- Before creating or pushing any `vX.Y.Z` release tag, ALWAYS bump `"version"` in `mygo.json` to `X.Y.Z` and add the matching entry to `CHANGELOG.md` first. The GitHub Actions `Release` workflow validates that the tag matches `mygo.json`.
- Keep documentation aligned with user-visible behavior and shortcuts.
