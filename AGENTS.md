# lpk2fpk — Agent Guidelines

## Go Version

- Target: **Go 1.24** (go.mod: `go 1.24`, runtime: 1.24.3)

## Modern Go (JetBrains Guidelines)

Always use features up to Go 1.24. Key rules:

- `max(a, b)` / `min(a, b)` instead of if-else
- `slices.Contains`, `slices.Index`, `slices.SortFunc` instead of manual loops
- `slices.Compact`, `slices.Clip`, `slices.Clone` for slice manipulation
- `maps.Clone`, `maps.Copy`, `maps.DeleteFunc` for map manipulation
- `cmp.Or(a, b, "default")` instead of nil/empty checks
- `strings.Cut` / `strings.CutPrefix` / `strings.CutSuffix` instead of Index+slice
- `clear(m)` / `clear(s)` to zero maps and slices
- `strings.SplitSeq`, `strings.FieldsSeq` when iterating split results
- `t.Context()` in tests instead of `context.WithCancel(context.Background())`
- `omitzero` in JSON struct tags for `time.Duration`, `time.Time`, structs, slices, maps
- `b.Loop()` in benchmarks instead of `for i := 0; i < b.N; i++`
- `any` instead of `interface{}`
- Prefer `errors.Is` / `errors.As` over direct equality checks

## Testing Conventions (cc-skills-golang)

- Table-driven tests with named subtests (`t.Run`)
- Independent tests use `t.Parallel()`
- Test observable behavior, not implementation details
- Keep unit tests fast, use `//go:build integration` for integration tests
- `gotests` for scaffolding: `gotests -all -w <file>.go`
- Run: `go test -race ./...`

## Project Structure

- CLI entry: `main.go` (thin — flag parse, call `Convert()`)
- `manifest.go` — YAML parsing, `ManifestMeta`, `ParseManifest()`
- `lpk.go` — LPK extraction (tar/zip), content reading
- `fpk_builder.go` — FPK output generation
- `convert.go` — `Converter` orchestrator

## Code Style

- No comments unless explaining why, not what
- No emoji in code
- Error wrapping with `%w`
- `fmt.Errorf("context: %w", err)` pattern throughout
