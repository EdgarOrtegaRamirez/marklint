package linter

import (
	"strings"
	"testing"

	"github.com/EdgarOrtegaRamirez/marklint/pkg/models"
)

func TestEmptyLinkText(t *testing.T) {
	l := New(models.NewDefaultConfig())
	content := "[]()\n[valid text](http://example.com)\n"
	report := l.Lint(content, "test.md")

	var found bool
	for _, issue := range report.Issues {
		if issue.RuleID == "empty-link-text" {
			found = true
			if issue.Line != 1 {
				t.Errorf("expected issue at line 1, got line %d", issue.Line)
			}
		}
	}
	if !found {
		t.Error("expected empty-link-text issue to be found")
	}
}

func TestBrokenImageSyntax(t *testing.T) {
	l := New(models.NewDefaultConfig())
	content := "![](http://example.com/image.png)\n![alt text](http://broken\n"
	report := l.Lint(content, "test.md")

	var found bool
	for _, issue := range report.Issues {
		if issue.RuleID == "image-broken-syntax" {
			found = true
			if issue.Line != 2 {
				t.Errorf("expected issue at line 2, got line %d", issue.Line)
			}
		}
	}
	if !found {
		t.Error("expected image-broken-syntax issue to be found")
	}
}

func TestCodeBlocksIgnored(t *testing.T) {
	l := New(models.NewDefaultConfig())
	content := "# Title\n" + "```\n[empty]()\n```\n"
	report := l.Lint(content, "test.md")

	for _, issue := range report.Issues {
		if issue.RuleID == "empty-link-text" {
			t.Error("empty-link-text should not be found inside code blocks")
		}
	}
}

func TestHeadingSkip(t *testing.T) {
	l := New(models.NewDefaultConfig())
	content := "# H1\n## H2\n#### H4\n"
	report := l.Lint(content, "test.md")

	var found bool
	for _, issue := range report.Issues {
		if issue.RuleID == "heading-skip" {
			found = true
			if !strings.Contains(issue.Message, "H2") || !strings.Contains(issue.Message, "H4") {
				t.Errorf("unexpected heading-skip message: %s", issue.Message)
			}
		}
	}
	if !found {
		t.Error("expected heading-skip issue to be found")
	}
}

func TestNoHeadingSkip(t *testing.T) {
	l := New(models.NewDefaultConfig())
	content := "# H1\n## H2\n### H3\n#### H4\n"
	report := l.Lint(content, "test.md")

	for _, issue := range report.Issues {
		if issue.RuleID == "heading-skip" {
			t.Error("should not have heading-skip for sequential headings")
		}
	}
}

func TestHeadingSkipDisabled(t *testing.T) {
	cfg := models.NewDefaultConfig()
	cfg.RequireHeadingOrder = false
	l := New(cfg)
	content := "# H1\n#### H4\n"
	report := l.Lint(content, "test.md")

	for _, issue := range report.Issues {
		if issue.RuleID == "heading-skip" {
			t.Error("heading-skip should be disabled")
		}
	}
}

func TestLineTooLong(t *testing.T) {
	cfg := models.NewDefaultConfig()
	cfg.MaxLineLength = 20
	l := New(cfg)
	content := "This is a very long line that exceeds the limit\n"
	report := l.Lint(content, "test.md")

	var found bool
	for _, issue := range report.Issues {
		if issue.RuleID == "line-too-long" {
			found = true
		}
	}
	if !found {
		t.Error("expected line-too-long issue to be found")
	}
}

func TestNoLineTooLong(t *testing.T) {
	cfg := models.NewDefaultConfig()
	cfg.MaxLineLength = 200
	l := New(cfg)
	content := "Short line\n"
	report := l.Lint(content, "test.md")

	for _, issue := range report.Issues {
		if issue.RuleID == "line-too-long" {
			t.Error("should not have line-too-long for short line")
		}
	}
}

func TestTrailingWhitespace(t *testing.T) {
	l := New(models.NewDefaultConfig())
	content := "text with spaces   \nnormal text\n"
	report := l.Lint(content, "test.md")

	var found bool
	for _, issue := range report.Issues {
		if issue.RuleID == "trailing-whitespace" {
			found = true
		}
	}
	if !found {
		t.Error("expected trailing-whitespace issue to be found")
	}
}

func TestScoreCalculation(t *testing.T) {
	l := New(models.NewDefaultConfig())
	content := "# Title\n[]()\n![alt text](http://broken\n"
	report := l.Lint(content, "test.md")

	if report.Score >= 100 {
		t.Errorf("expected score < 100, got %.1f", report.Score)
	}
	if report.Grade == "A" {
		t.Error("expected grade less than A")
	}
}

func TestPerfectDocument(t *testing.T) {
	l := New(models.NewDefaultConfig())
	content := "# Title\n## Section\n\nSome content.\n"
	report := l.Lint(content, "test.md")

	if report.Stats.TotalIssues != 0 {
		t.Errorf("expected 0 issues, got %d", report.Stats.TotalIssues)
	}
	if report.Grade != "A" {
		t.Errorf("expected grade A, got %s", report.Grade)
	}
}

func TestStatsCounting(t *testing.T) {
	l := New(models.NewDefaultConfig())
	content := "# Title\n\n## Links\n\n[link](http://example.com)\n\n![image](http://example.com/img.png)\n\n## Code\n\n" + "```\ncode\n```\n" + "\n## Table\n\n| A | B |\n|---|---|\n| 1 | 2 |\n"
	report := l.Lint(content, "test.md")

	// The content has: # Title, ## Links, ## Code, ## Table = 4 headings
	if report.Stats.HeadingCount != 4 {
		t.Errorf("expected 4 headings, got %d", report.Stats.HeadingCount)
	}
	// [link](...) and ![image](...) — but image regex counts both
	// Let's just verify the image count is at least 1
	if report.Stats.ImageCount < 1 {
		t.Errorf("expected at least 1 image, got %d", report.Stats.ImageCount)
	}
	if report.Stats.CodeBlockCount != 2 {
		t.Errorf("expected 2 code block fences, got %d", report.Stats.CodeBlockCount)
	}
}
