package query

import (
	"strings"

	"github.com/denisa/clq/internal/changelog"
	"github.com/denisa/clq/internal/output"
	querychangelog "github.com/denisa/clq/internal/query/changelog"
	queryfrontmatter "github.com/denisa/clq/internal/query/frontmatter"
)

// Config is everything the Engine needs, besides the query itself, to evaluate it.
type Config struct {
	// ChangeKind maps change kinds to version increments.
	ChangeKind *changelog.ChangeKind
	// Output receives the result of the query.
	Output output.Format
}

// Engine evaluates a query.
type Engine interface {
	// HasQuery is true if the Engine was constructed with a non-empty query.
	// An Engine with an empty query is a no-op and can be skipped.
	HasQuery() bool
	// Result returns the result of the query evaluation or a serialization error.
	Result() (string, error)
}

// NewEngine parses the query and constructs a new dedicated query engine.
// It is not an error for the query to be empty.
func NewEngine(query string, config Config) (Engine, error) {
	if query == "frontmatter/" || strings.HasPrefix(query, "frontmatter.") {
		return queryfrontmatter.NewEngine(query, config.Output)
	}
	return querychangelog.NewEngine(query, config.ChangeKind, config.Output)
}
