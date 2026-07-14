package reporter

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/EdgarOrtegaRamirez/marklint/pkg/models"
)

// Text outputs the report in a human-readable format.
func Text(report *models.Report, w *os.File) {
	fmt.Fprintf(w, "\n")
	fmt.Fprintf(w, "═══ %s ═══\n", report.File)
	fmt.Fprintf(w, "\n")

	if len(report.Issues) == 0 {
		fmt.Fprintf(w, "  ✅ No issues found!\n")
	} else {
		// Group by severity
		for _, sev := range []models.Severity{models.Critical, models.Warning, models.Info} {
			var count int
			for _, issue := range report.Issues {
				if issue.Severity == sev {
					count++
				}
			}
			if count == 0 {
				continue
			}

			prefix := "⚠️ "
			switch sev {
			case models.Critical:
				prefix = "🔴 "
			case models.Warning:
				prefix = "⚠️ "
			case models.Info:
				prefix = "ℹ️ "
			}

			fmt.Fprintf(w, "  %s %d %s\n", prefix, count, severityLabel(sev))

			for _, issue := range report.Issues {
				if issue.Severity != sev {
					continue
				}
				fmt.Fprintf(w, "    Line %d: %s [%s]\n", issue.Line, issue.Message, issue.RuleID)
				if issue.Context != "" {
					fmt.Fprintf(w, "      → %s\n", truncate(issue.Context, 80))
				}
			}
			fmt.Fprintf(w, "\n")
		}
	}

	fmt.Fprintf(w, "  ──────────────────────\n")
	fmt.Fprintf(w, "  Score: %s (%.1f/100)\n", gradeSymbol(report.Grade), report.Score)
	fmt.Fprintf(w, "  Lines: %d | Issues: %d\n", report.TotalLines, report.Stats.TotalIssues)
	fmt.Fprintf(w, "\n")
}

// JSON outputs the report as JSON.
func JSON(report *models.Report, w *os.File) {
	// Build serializable output
	type IssueOut struct {
		RuleID   string `json:"rule_id"`
		RuleName string `json:"rule_name"`
		Severity string `json:"severity"`
		Message  string `json:"message"`
		Line     int    `json:"line"`
		Column   int    `json:"column"`
		Context  string `json:"context,omitempty"`
		Category string `json:"category"`
	}

	type StatsOut struct {
		TotalIssues    int `json:"total_issues"`
		Critical       int `json:"critical"`
		Warning        int `json:"warning"`
		Info           int `json:"info"`
		HeadingCount   int `json:"heading_count"`
		LinkCount      int `json:"link_count"`
		ImageCount     int `json:"image_count"`
		TableCount     int `json:"table_count"`
		CodeBlockCount int `json:"code_block_count"`
	}

	type ReportOut struct {
		File  string   `json:"file"`
		Issues []IssueOut `json:"issues"`
		TotalLines int    `json:"total_lines"`
		Stats    StatsOut `json:"stats"`
		Score    float64  `json:"score"`
		Grade    string   `json:"grade"`
	}

	out := ReportOut{
		File:     report.File,
		TotalLines: report.TotalLines,
		Stats: StatsOut{
			TotalIssues:    report.Stats.TotalIssues,
			Critical:       report.Stats.Critical,
			Warning:        report.Stats.Warning,
			Info:           report.Stats.Info,
			HeadingCount:   report.Stats.HeadingCount,
			LinkCount:      report.Stats.LinkCount,
			ImageCount:     report.Stats.ImageCount,
			TableCount:     report.Stats.TableCount,
			CodeBlockCount: report.Stats.CodeBlockCount,
		},
		Score: report.Score,
		Grade: report.Grade,
	}

	for _, issue := range report.Issues {
		out.Issues = append(out.Issues, IssueOut{
			RuleID:   issue.RuleID,
			RuleName: issue.RuleName,
			Severity: string(issue.Severity),
			Message:  issue.Message,
			Line:     issue.Line,
			Column:   issue.Column,
			Context:  issue.Context,
			Category: issue.Category,
		})
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.Encode(out)
}

// GitHub outputs issues in GitHub Actions annotation format.
func GitHub(report *models.Report, w *os.File) {
	for _, issue := range report.Issues {
		switch issue.Severity {
		case models.Critical:
			fmt.Fprintf(w, "::error file=%s,line=%d,col=%d::[%s] %s\n",
				report.File, issue.Line, issue.Column, issue.RuleID, issue.Message)
		case models.Warning:
			fmt.Fprintf(w, "::warning file=%s,line=%d,col=%d::[%s] %s\n",
				report.File, issue.Line, issue.Column, issue.RuleID, issue.Message)
		case models.Info:
			fmt.Fprintf(w, "::notice file=%s,line=%d,col=%d::[%s] %s\n",
				report.File, issue.Line, issue.Column, issue.RuleID, issue.Message)
		}
	}
}

func severityLabel(sev models.Severity) string {
	switch sev {
	case models.Critical:
		return "Critical Issues"
	case models.Warning:
		return "Warnings"
	case models.Info:
		return "Info"
	default:
		return "Unknown"
	}
}

func gradeSymbol(grade string) string {
	symbols := map[string]string{
		"A": "🌟",
		"B": "✅",
		"C": "👍",
		"D": "⚠️",
		"F": "❌",
	}
	if s, ok := symbols[grade]; ok {
		return s + " " + grade
	}
	return grade
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
