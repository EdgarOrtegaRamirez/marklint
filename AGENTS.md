# AGENTS.md

## Project Overview
marklint is a Markdown linter CLI written in Go. It scans Markdown files for common issues including empty links, broken images, heading level skips, long lines, and trailing whitespace. It produces scored reports with A–F grades.

## Architecture

### Core Modules

1. **models/** — Data structures (Config, Issue, Report, Severity)
2. **linter/** — Analysis engine with 10+ linting rules
3. **reporter/** — Output formatters (text, JSON, GitHub annotations)
4. **cmd/marklint/** — CLI entrypoint

### CLI Commands
- `marklint <file.md>...` — Lint one or more Markdown files
- `marklint --json` — JSON output
- `marklint --github` — GitHub Actions annotations
- `marklint --no-heading-order` — Disable heading level check
- `marklint --allow-empty-alt` — Allow images without alt text
- `marklint --max-line-length <n>` — Custom max line length
- `marklint -v` — Print version

## Testing
```bash
go test ./pkg/linter/ -v
```

## Adding New Rules
1. Add a new `checkXxx` method in `pkg/linter/linter.go`
2. Call it from the `Lint()` method loop
3. Add tests in `pkg/linter/linter_test.go`
4. Update README.md rules table
