# Agent Instructions

## Go conventions

Follow idiomatic Go in all code and project structure:

- **Project layout:** executables live in `cmd/<name>/main.go`; library packages live in the module root or named subdirectories. Avoid deep nesting.
- **Package names:** short, lowercase, no underscores. One package per directory.
- **Naming:** `MixedCaps` for exported identifiers, `camelCase` for unexported. Avoid stutter (`detector.Detector` is fine; `detector.DetectorInterface` is not).
- **Error handling:** return errors explicitly; never ignore them with `_` unless there is a documented reason. Wrap errors with `fmt.Errorf("...: %w", err)` when adding context.
- **Formatting:** all Go files must be `gofmt`-clean. Run `gofmt -w` or `goimports -w` before committing.
- **Interfaces:** define them where they are *used*, not where the type is defined. Keep them small.
- **`init()`:** acceptable for self-registration patterns (this repo uses it deliberately); avoid in other contexts.
- **Comments:** exported identifiers get a doc comment starting with the identifier name. Unexported code only gets comments when the reason is non-obvious.
- **Modules:** keep `go.mod` tidy (`go mod tidy` after adding or removing dependencies). Pin to a minimum Go version that the code actually requires.
- **Build artifacts:** compiled binaries go in `bin/`; `bin/` is `.gitignore`d. Use the `Makefile` for builds.

## Testing

- Place tests in `_test.go` files alongside the code they test.
- Prefer table-driven tests for functions with multiple input/output cases.
- Use `testify/assert` or `testify/require` only if it's already a dependency; otherwise use the stdlib `testing` package directly.
- Integration tests or tests with external dependencies should be guarded with `t.Skip` or a build tag so `go test ./...` passes without network access.

## README maintenance

Update the relevant `README.md` whenever you:

- Add, remove, or rename a package, detector, or binary
- Change how the project is built or run
- Add a new dependency that a reader would notice
- Change the purpose or scope of a module

Keep README examples runnable — if a code block or command would no longer work after your change, fix it before committing.
