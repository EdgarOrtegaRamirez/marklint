# marklint

**Markdown Linter CLI** — fast, comprehensive Markdown document analysis with scoring, severity levels, and CI/CD output.

> No existing Markdown linter does both static analysis and CI annotations in a single fast Go CLI.

marklint scans Markdown files for common issues including empty link text, broken image syntax, heading level skips, long lines, trailing whitespace, and more. It produces a scored report with A–F grades and supports multiple output formats including GitHub Actions annotations.

## Features

- **🔍 10+ Linting Rules** — Empty links, broken images, heading order, line length, trailing whitespace, long alt text
- **📊 Scoring System** — Weighted 0–100 score with A–F letter grades based on issue severity
- **🔴 Severity Levels** — Critical (exit 1), Warning, and Info categories
- **📋 Multiple Output** — Terminal text, JSON for pipelines, GitHub Actions annotations
- **⚡ Fast** — Single-pass analysis, zero external dependencies

## Rules

| Rule | Severity | Description |
|------|----------|-------------|
| `empty-link-text` | 🔴 Critical | Links with no text content: `[]()` |
| `image-broken-syntax` | 🔴 Critical | Images with unclosed parenthesis: `![alt](url` |
| `heading-skip` | ⚠️ Warning | Heading level jumps (H1→H4 without H2/H3) |
| `line-too-long` | ⚠️ Warning | Lines exceeding configurable max length (default 120) |
| `alt-text-too-long` | ⚠️ Warning | Image alt text exceeds 150 characters |
| `trailing-whitespace` | ℹ️ Info | Trailing spaces on a line |

## Installation

```bash
# Download prebuilt binary
curl -sSfL https://github.com/EdgarOrtegaRamirez/marklint/releases/latest/download/marklint -o marklint
chmod +x marklint
sudo mv marklint /usr/local/bin/

# Or build from source
go install github.com/EdgarOrtegaRamirez/marklint@latest
```

## Usage

```bash
# Lint a single file
marklint README.md

# Lint multiple files
marklint docs/*.md

# JSON output for CI/CD pipelines
marklint --json README.md

# GitHub Actions annotation format
marklint --github .

# Pipe from stdin
cat page.md | marklint

# Custom max line length
marklint --max-line-length 100 .
```

## Configuration Options

| Flag | Description | Default |
|------|-------------|---------|
| `--json`, `-j` | Output as JSON | `text` |
| `--github` | GitHub Actions annotation format | `text` |
| `--no-heading-order` | Disable heading level check | enabled |
| `--allow-empty-alt` | Allow images without alt text | disabled |
| `--max-line-length`, `-m` | Max line length (0 = unlimited) | `120` |

## Score Breakdown

Issues are penalized based on severity:

- **Critical**: -15 points each
- **Warning**: -5 points each
- **Info**: -1 point each

| Score | Grade | Symbol |
|-------|-------|--------|
| 90–100 | A | 🌟 |
| 80–89 | B | ✅ |
| 70–79 | C | 👍 |
| 60–69 | D | ⚠️ |
| 0–59 | F | ❌ |

## CI/CD Integration

### GitHub Actions

```yaml
- name: Lint Markdown
  run: marklint --github .
```

### Makefile

```makefile
lint:
	@marklint --github .
```

## Examples

### Before (issues detected):

```markdown
# Title

[]()

![Missing paren](http://example.com/

#### Skip from H2 to H4
```

**Result:** 3 issues found — score F (57/100)

### After (clean):

```markdown
# Title

## Section

[Descriptive text](http://example.com)

![Alt text](http://example.com/image.png)
```

**Result:** 0 issues — score A (100/100)

## Architecture

- `pkg/models/` — Data models (Issue, Report, Config, Severity)
- `pkg/linter/` — Core analysis engine with 10+ rules
- `pkg/reporter/` — Output formatters (text, JSON, GitHub annotations)
- `cmd/marklint/` — CLI entrypoint

## License

MIT
