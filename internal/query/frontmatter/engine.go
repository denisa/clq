package frontmatter

import (
	"fmt"
	"strings"

	"github.com/denisa/clq/internal/output"
)

// Engine evaluates a "frontmatter." query against the changelog's front matter.
type Engine struct {
	output  output.Format
	queries []string
}

// NewEngine parses the query and constructs a new dedicated query engine.
// It is not an error for the query to be empty.
func NewEngine(query string, outputFormat output.Format) (*Engine, error) {
	if query == "" {
		return &Engine{output: outputFormat}, nil
	}

	queries := strings.Split(strings.TrimPrefix(query, "frontmatter."), ".")
	if len(queries) < 2 {
		return nil, fmt.Errorf("frontmatter query requires at least two attributes")
	}

	return &Engine{output: outputFormat, queries: queries}, nil
}

// Evaluate writes the value selected by the query in the metadata, if present.
func (qe *Engine) Evaluate(metadata map[string]any) {
	if !qe.HasQuery() {
		return
	}

	var value any = metadata
	for _, attribute := range qe.queries {
		fields, ok := value.(map[string]any)
		if !ok {
			return
		}
		value = fields[attribute]
		if value == nil {
			return
		}
	}
	qe.output.Set(fmt.Sprint(value))
}

// HasQuery is true if the engine was constructed with a non-empty query.
func (qe *Engine) HasQuery() bool { return len(qe.queries) > 0 }

// Result returns the result of the query evaluation.
func (qe *Engine) Result() string {
	return qe.output.Result()
}
