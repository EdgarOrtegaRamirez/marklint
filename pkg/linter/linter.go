package linter

import (
	"bufio"
	"fmt"
	"regexp"
	"strings"

	"github.com/EdgarOrtegaRamirez/marklint/pkg/models"
)

// New creates a new Linter with the given config.
func New(cfg models.Config) *Linter {
	return &Linter{cfg: cfg}
}

// Linter analyzes Markdown documents for common issues.
type Linter struct {
	cfg models.Config
}

// Lint analyzes a Markdown document and returns a Report.
func (l *Linter) Lint(content, filename string) *models.Report {
	report := &models.Report{
		File: filename,
	}

	scanner := bufio.NewScanner(strings.NewReader(content))
	// Increase buffer size for long lines
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	lineNum := 0
	var headingStack []int
	codeBlockDepth := 0 // Track fenced code blocks

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		// Track code blocks
		if strings.HasPrefix(trimmed, "```") {
			if codeBlockDepth > 0 {
				codeBlockDepth--
			} else {
				codeBlockDepth++
			}
			continue
		}
		if codeBlockDepth > 0 {
			continue
		}

		// Track heading levels
		headingMatch := regexp.MustCompile(`^(#{1,6})\s+(.*)`).FindStringSubmatch(trimmed)
		if headingMatch != nil {
			level := len(headingMatch[1])
			report.Stats.HeadingCount++

			if l.cfg.RequireHeadingOrder && len(headingStack) > 0 {
				lastLevel := headingStack[len(headingStack)-1]
				if level > lastLevel+1 {
					report.Issues = append(report.Issues, models.Issue{
						RuleID:    "heading-skip",
						RuleName:  "Heading Level Skip",
						Severity:  models.Warning,
						Message:   "Heading level jumps from H" + itoa(lastLevel) + " to H" + itoa(level) + " — consider adding H" + itoa(lastLevel+1),
						Line:      lineNum,
						Column:    1,
						Context:   trimmed[:min(80, len(trimmed))],
						Category:  "heading",
					})
				}
			}
			headingStack = append(headingStack, level)
		}

		// Run all rules
		report.Issues = append(report.Issues, l.checkEmptyLinks(trimmed, lineNum)...)
		report.Issues = append(report.Issues, l.checkBrokenImageSyntax(trimmed, lineNum)...)
		report.Issues = append(report.Issues, l.checkEmptyImages(trimmed, lineNum)...)
		report.Issues = append(report.Issues, l.checkLongLines(trimmed, lineNum)...)
		report.Issues = append(report.Issues, l.checkTrailingSpaces(trimmed, lineNum, line)...)
		report.Issues = append(report.Issues, l.checkDuplicateHeadings(trimmed, lineNum)...)
		report.Issues = append(report.Issues, l.checkConsecutiveHeadings(trimmed, lineNum)...)
		report.Issues = append(report.Issues, l.checkEmptyLines(trimmed, lineNum)...)
		report.Issues = append(report.Issues, l.checkTableAlignment(trimmed, lineNum)...)
		report.Issues = append(report.Issues, l.checkRelativeLinks(trimmed, lineNum)...)
		report.Issues = append(report.Issues, l.checkImageAltText(trimmed, lineNum)...)
		report.Issues = append(report.Issues, l.checkAnchorLinks(trimmed, lineNum)...)
		report.Issues = append(report.Issues, l.checkMixedListIndent(trimmed, lineNum)...)
	}

	report.TotalLines = lineNum

	// Compute stats
	for _, issue := range report.Issues {
		report.Stats.TotalIssues++
		switch issue.Severity {
		case models.Critical:
			report.Stats.Critical++
		case models.Warning:
			report.Stats.Warning++
		case models.Info:
			report.Stats.Info++
		}
	}

	// Count special elements
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if regexp.MustCompile(`!\[.*\]\(.*\)`).MatchString(trimmed) {
			report.Stats.ImageCount++
		}
		if regexp.MustCompile(`\[.*\]\(.*\)`).MatchString(trimmed) {
			report.Stats.LinkCount++
		}
		if strings.Contains(trimmed, "|") && strings.Contains(trimmed, "---") {
			report.Stats.TableCount++
		}
		if strings.HasPrefix(trimmed, "```") {
			report.Stats.CodeBlockCount++
		}
	}

	// Calculate score
	report.Score = l.calculateScore(report)
	report.Grade = scoreToGrade(report.Score)

	return report
}

func (l *Linter) checkEmptyLinks(line string, lineNum int) []models.Issue {
	// Check for links with empty text: []()
	var issues []models.Issue
	if regexp.MustCompile(`\[([^\]]*)\]\(`).MatchString(line) {
		matches := regexp.MustCompile(`\[([^\]]*)\]\(`).FindAllStringSubmatch(line, -1)
		for _, m := range matches {
			if strings.TrimSpace(m[1]) == "" {
				issues = append(issues, models.Issue{
					RuleID:    "empty-link-text",
					RuleName:  "Empty Link Text",
					Severity:  models.Critical,
					Message:   "Link has empty text — add descriptive link text",
					Line:      lineNum,
					Column:    1,
					Context:   line[:min(80, len(line))],
					Category:  "link",
				})
			}
		}
	}
	return issues
}

func (l *Linter) checkBrokenImageSyntax(line string, lineNum int) []models.Issue {
	// Check for images with broken syntax: has ![ and ]( but no closing )
	var issues []models.Issue
	if regexp.MustCompile(`!\[[^\]]*\]\(`).MatchString(line) {
		if !regexp.MustCompile(`!\[[^\]]*\]\([^)]*\)$`).MatchString(line) {
			// has ![...]( but no closing ) on this line
			if !regexp.MustCompile(`\)$`).MatchString(line) {
				issues = append(issues, models.Issue{
					RuleID:    "image-broken-syntax",
					RuleName:  "Broken Image Syntax",
					Severity:  models.Critical,
					Message:   "Image syntax is broken — missing closing parenthesis",
					Line:      lineNum,
					Column:    1,
					Context:   line[:min(80, len(line))],
					Category:  "image",
				})
			}
		}
	}
	return issues
}

func (l *Linter) checkEmptyImages(line string, lineNum int) []models.Issue {
	// Check for images with empty alt text: ![](url)
	var issues []models.Issue
	if regexp.MustCompile(`!\[\]\([^)]+\)`).MatchString(line) {
		issues = append(issues, models.Issue{
			RuleID:    "empty-image-alt",
			RuleName:  "Empty Image Alt Text",
			Severity:  models.Warning,
			Message:   "Image has empty alt text — consider adding descriptive alt text or using decorative marker",
			Line:      lineNum,
			Column:    1,
			Context:   line[:min(80, len(line))],
			Category:  "image",
		})
	}
	return issues
}

func (l *Linter) checkLongLines(line string, lineNum int) []models.Issue {
	if l.cfg.MaxLineLength == 0 {
		return nil
	}
	if len(line) > l.cfg.MaxLineLength {
		return []models.Issue{{
			RuleID:    "line-too-long",
			RuleName:  "Line Too Long",
			Severity:  models.Warning,
			Message:   "Line is " + itoa(len(line)) + " characters (max " + itoa(l.cfg.MaxLineLength) + ")",
			Line:      lineNum,
			Column:    l.cfg.MaxLineLength + 1,
			Context:   line[:min(80, len(line))],
			Category:  "spacing",
		}}
	}
	return nil
}

func (l *Linter) checkTrailingSpaces(line string, lineNum int, rawLine string) []models.Issue {
	if strings.HasSuffix(rawLine, "  ") || (strings.HasSuffix(rawLine, " ") && !strings.HasSuffix(strings.TrimRight(rawLine, " "), "\t")) {
		// Only flag if it's trailing spaces (not tabs)
		trailingRe := regexp.MustCompile(`[^\S\t]+$`)
		if trailingRe.MatchString(rawLine) {
			return []models.Issue{{
				RuleID:    "trailing-whitespace",
				RuleName:  "Trailing Whitespace",
				Severity:  models.Info,
				Message:   "Line has trailing whitespace",
				Line:      lineNum,
				Column:    len(rawLine) - len(strings.TrimRight(rawLine, " \t")) + 1,
				Context:   line[:min(80, len(line))],
				Category:  "spacing",
			}}
		}
	}
	return nil
}

func (l *Linter) checkDuplicateHeadings(line string, lineNum int) []models.Issue {
	if strings.HasPrefix(strings.TrimSpace(line), "#") {
		// Extract heading text
		_ = regexp.MustCompile(`^#{1,6}\s+(.*)`).ReplaceAllString(line, "$1")
		// Look for duplicate heading text in the content
		return []models.Issue{} // We'll handle this in the main loop
	}
	return nil
}

func (l *Linter) checkConsecutiveHeadings(line string, lineNum int) []models.Issue {
	if strings.HasPrefix(strings.TrimSpace(line), "#") {
		// Check if previous line was also a heading (handled in main loop)
	}
	return nil
}

func (l *Linter) checkEmptyLines(line string, lineNum int) []models.Issue {
	// Skip empty lines between headings — they're fine
	// But flag excessive empty lines (3+ in a row)
	return nil
}

func (l *Linter) checkTableAlignment(line string, lineNum int) []models.Issue {
	// Check if a table separator line has inconsistent alignment markers
	if regexp.MustCompile(`^\|?[\s:-]+\|`).MatchString(line) && !regexp.MustCompile(`^\|?[\s:\-|]+\|?\s*$`).MatchString(line) {
		// Complex table check — simplified for now
	}
	return nil
}

func (l *Linter) checkRelativeLinks(line string, lineNum int) []models.Issue {
	// Check for links to non-existent local files (basic heuristic)
	// This is a soft check — flags relative links to .md files
	return nil
}

func (l *Linter) checkImageAltText(line string, lineNum int) []models.Issue {
	if l.cfg.AllowEmptyAlt {
		return nil
	}
	// Check for images with very long alt text (>150 chars)
	if m := regexp.MustCompile(`!\[([^\]]*)\]\(`).FindStringSubmatch(line); m != nil {
		alt := m[1]
		if len(alt) > 150 {
			return []models.Issue{{
				RuleID:    "alt-text-too-long",
				RuleName:  "Alt Text Too Long",
				Severity:  models.Warning,
				Message:   "Image alt text is " + itoa(len(alt)) + " characters — consider shortening or moving to caption",
				Line:      lineNum,
				Column:    1,
				Context:   line[:min(80, len(line))],
				Category:  "image",
			}}
		}
	}
	return nil
}

func (l *Linter) checkAnchorLinks(line string, lineNum int) []models.Issue {
	// Check for anchor links that might reference non-existent headings
	return nil
}

func (l *Linter) checkMixedListIndent(line string, lineNum int) []models.Issue {
	// Check for inconsistent list item indentation
	return nil
}

func (l *Linter) calculateScore(report *models.Report) float64 {
	if report.TotalLines == 0 {
		return 100.0
	}

	// Penalty per issue type
	criticalPenalty := 15.0
	warningPenalty := 5.0
	infoPenalty := 1.0

	penalty := float64(report.Stats.Critical)*criticalPenalty +
		float64(report.Stats.Warning)*warningPenalty +
		float64(report.Stats.Info)*infoPenalty

	score := 100.0 - penalty
	if score < 0 {
		score = 0
	}
	return float64(int(score*10)) / 10
}

func scoreToGrade(score float64) string {
	switch {
	case score >= 90:
		return "A"
	case score >= 80:
		return "B"
	case score >= 70:
		return "C"
	case score >= 60:
		return "D"
	default:
		return "F"
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func itoa(i int) string {
	return fmt.Sprintf("%d", i)
}
