package models



// Severity represents the severity level of a lint issue.
type Severity string

const (
	Critical Severity = "critical"
	Warning  Severity = "warning"
	Info     Severity = "info"
)

// Rule represents a single linting rule.
type Rule struct {
	ID          string
	Name        string
	Description string
	Severity    Severity
	Category    string // heading, link, image, spacing, table, syntax, etc.
}

// Issue represents a linting issue found in a Markdown document.
type Issue struct {
	RuleID    string
	RuleName  string
	Severity  Severity
	Message   string
	Line      int
	Column    int
	Context   string // The problematic line content
	Category  string
}

// Report contains the full linting results for a document.
type Report struct {
	File       string
	Issues     []Issue
	TotalLines int
	Stats      Stats
	Score      float64
	Grade      string
}

// Stats contains summary statistics for the lint report.
type Stats struct {
	TotalIssues  int
	Critical     int
	Warning      int
	Info         int
	HeadingCount int
	LinkCount    int
	ImageCount   int
	TableCount   int
	CodeBlockCount int
}

// Config holds the linter configuration.
type Config struct {
	// SeverityFilter only reports issues at or above this severity.
	SeverityFilter Severity
	// ExcludeRules disables specific rules by ID.
	ExcludeRules []string
	// IncludeRules only runs these rules by ID.
	IncludeRules []string
	// MaxLineLength maximum allowed line length (0 = unlimited).
	MaxLineLength int
	// RequireHeadingOrder if true, enforces sequential heading levels.
	RequireHeadingOrder bool
	// AllowEmptyAlt if true, allows images without alt text.
	AllowEmptyAlt bool
	// OutputFormat output format: "text", "json", "github".
	OutputFormat string
}

func NewDefaultConfig() Config {
	return Config{
		SeverityFilter:        Info,
		MaxLineLength:         120,
		RequireHeadingOrder:   true,
		AllowEmptyAlt:         false,
		OutputFormat:          "text",
	}
}
