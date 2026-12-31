package frontmatter

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/denisa/clq/internal/output"
)

// Engine evaluates a "frontmatter." query against the changelog's front matter.
type Engine struct {
	output     output.Format
	queries    []fieldSelector
	collection bool
	root       bool
}

type fieldSelector struct {
	field      string
	index      int
	hasIndex   bool
	collection bool
}

// NewEngine parses the query and constructs a new dedicated query engine.
// It is not an error for the query to be empty.
func NewEngine(query string, outputFormat output.Format) (*Engine, error) {
	if query == "" {
		return &Engine{output: outputFormat}, nil
	}

	if query == "frontmatter/" {
		return &Engine{output: outputFormat, root: true}, nil
	}

	query = strings.TrimPrefix(query, "frontmatter.")
	query = strings.TrimSuffix(query, "/")
	queryElements := strings.Split(query, ".")
	if len(queryElements) == 1 && queryElements[0] == "" {
		return nil, fmt.Errorf("frontmatter query requires at least one attribute")
	}

	qe := &Engine{output: outputFormat}
	for _, element := range queryElements {
		selector, err := parseFieldSelector(element)
		if err != nil {
			return nil, err
		}
		qe.queries = append(qe.queries, selector)
		qe.collection = qe.collection || selector.collection
	}
	if qe.collection {
		outputFormat.SetCollection()
	}
	return qe, nil
}

func parseFieldSelector(element string) (fieldSelector, error) {
	selector := fieldSelector{field: element}
	open := strings.IndexByte(element, '[')
	close := strings.IndexByte(element, ']')
	if open == -1 && close == -1 {
		if element == "" {
			return fieldSelector{}, fmt.Errorf("frontmatter query contains an empty attribute")
		}
		return selector, nil
	}
	if open <= 0 || close != len(element)-1 || strings.ContainsAny(element[open+1:close], "[]") {
		return fieldSelector{}, fmt.Errorf("invalid frontmatter selector %q", element)
	}

	selector.field = element[:open]
	index := element[open+1 : close]
	if index == "" {
		selector.collection = true
		return selector, nil
	}
	for _, digit := range index {
		if digit < '0' || digit > '9' {
			return fieldSelector{}, fmt.Errorf("invalid frontmatter collection index %q", index)
		}
	}
	parsedIndex, err := strconv.Atoi(index)
	if err != nil {
		return fieldSelector{}, fmt.Errorf("invalid frontmatter collection index %q", index)
	}
	selector.index = parsedIndex
	selector.hasIndex = true
	return selector, nil
}

// Evaluate writes the value selected by the query in the metadata, if present.
func (qe *Engine) Evaluate(metadata map[string]any) {
	if !qe.HasQuery() {
		return
	}

	if qe.root {
		if metadata != nil {
			qe.output.SetValue(metadata)
		}
		return
	}

	values := []any{metadata}
	for _, selector := range qe.queries {
		var next []any
		for _, value := range values {
			fields, ok := value.(map[string]any)
			if !ok {
				continue
			}
			fieldValue, ok := fields[selector.field]
			if !ok || fieldValue == nil {
				continue
			}
			if selector.collection || selector.hasIndex {
				items, ok := collectionValues(fieldValue)
				if !ok {
					continue
				}
				if selector.collection {
					next = append(next, items...)
				} else if selector.index < len(items) {
					next = append(next, items[selector.index])
				}
				continue
			}
			next = append(next, fieldValue)
		}
		values = next
	}

	if qe.collection {
		collection := make([]any, len(values))
		copy(collection, values)
		qe.output.SetValue(collection)
	} else if len(values) != 0 && values[0] != nil {
		if isStructuredValue(values[0]) {
			qe.output.SetValue(values[0])
		} else {
			qe.output.Set(fmt.Sprint(values[0]))
		}
	}
}

func isStructuredValue(value any) bool {
	kind := reflect.ValueOf(value).Kind()
	return kind == reflect.Map || kind == reflect.Slice || kind == reflect.Array
}

func collectionValues(value any) ([]any, bool) {
	reflected := reflect.ValueOf(value)
	if !reflected.IsValid() || (reflected.Kind() != reflect.Slice && reflected.Kind() != reflect.Array) {
		return nil, false
	}
	values := make([]any, reflected.Len())
	for i := range values {
		values[i] = reflected.Index(i).Interface()
	}
	return values, true
}

// HasQuery is true if the engine was constructed with a non-empty query.
func (qe *Engine) HasQuery() bool { return qe.root || len(qe.queries) > 0 }

// Result returns the result of the query evaluation.
func (qe *Engine) Result() (string, error) {
	return qe.output.Result()
}
