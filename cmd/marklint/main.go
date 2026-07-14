package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/EdgarOrtegaRamirez/marklint/pkg/linter"
	"github.com/EdgarOrtegaRamirez/marklint/pkg/models"
	"github.com/EdgarOrtegaRamirez/marklint/pkg/reporter"
)

const version = "0.1.0"

func main() {
	cfg := models.NewDefaultConfig()
	readStdin := false

	args := os.Args[1:]
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		printUsage()
		return
	}

	if args[0] == "--version" || args[0] == "-v" {
		fmt.Printf("marklint v%s — Markdown linter\n", version)
		return
	}

	// Parse flags and collect files
	files := make([]string, 0)
	for _, arg := range args {
		switch arg {
		case "--json", "-j":
			cfg.OutputFormat = "json"
		case "--github":
			cfg.OutputFormat = "github"
		case "--no-heading-order":
			cfg.RequireHeadingOrder = false
		case "--allow-empty-alt":
			cfg.AllowEmptyAlt = true
		case "-":
			readStdin = true
		default:
			if !strings.HasPrefix(arg, "--") && !strings.HasPrefix(arg, "-") {
				files = append(files, arg)
			}
		}
	}

	l := linter.New(cfg)
	exitCode := 0

	// Handle stdin
	if readStdin || (len(files) == 0 && !readStdin) {
		var sb strings.Builder
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			sb.WriteString(scanner.Text())
			sb.WriteString("\n")
		}
		if err := scanner.Err(); err != nil {
			fmt.Fprintf(os.Stderr, "Error reading stdin: %v\n", err)
			os.Exit(1)
		}
		report := l.Lint(sb.String(), "<stdin>")
		printReport(report, cfg.OutputFormat)
		if report.Stats.Critical > 0 {
			exitCode = 1
		}
	}

	// Handle files
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading %s: %v\n", file, err)
			exitCode = 1
			continue
		}
		content := string(data)
		filename := filepath.Base(file)
		report := l.Lint(content, filename)
		printReport(report, cfg.OutputFormat)
		if report.Stats.Critical > 0 {
			exitCode = 1
		}
	}

	os.Exit(exitCode)
}

func printReport(report *models.Report, format string) {
	switch format {
	case "json":
		reporter.JSON(report, os.Stdout)
	case "github":
		reporter.GitHub(report, os.Stdout)
	default:
		reporter.Text(report, os.Stdout)
	}
}

func printUsage() {
	fmt.Println(`marklint — Markdown linter

Usage:
  marklint [options] <file.md>...
  cat file.md | marklint

Options:
  --format, -f <format>   Output format: text (default), json, github
  --json, -j              Shortcut for --format json
  --github                GitHub Actions annotation format
  --no-heading-order      Disable heading level order check
  --allow-empty-alt       Allow images with empty alt text
  --max-line-length <n>   Maximum line length (default: 120)
  --version, -v           Print version
  --help, -h              Show this help

Rules:
  empty-link-text        🔴 Links with empty text
  image-broken-syntax    🔴 Broken image syntax (missing paren)
  empty-image-alt        ⚠️ Images without alt text
  alt-text-too-long      ⚠️ Image alt text > 150 chars
  line-too-long          ⚠️ Lines exceeding max length
  heading-skip           ⚠️ Non-sequential heading levels
  trailing-whitespace    ℹ️ Trailing whitespace on lines

Exit codes:
  0  No critical issues
  1  Critical issues found or error

Examples:
  marklint README.md
  marklint --json docs/*.md
  marklint --github --max-line-length 100 .
  cat page.md | marklint`)
}
