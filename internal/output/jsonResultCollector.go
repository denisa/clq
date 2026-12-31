package output

import (
	"encoding/json"
	"fmt"

	"github.com/denisa/clq/internal/changelog"
)

// a jsonResultCollector produces a json-repesentation of the query result.
type jsonResultCollector struct {
	results    []jsonResult
	collection bool
}

type jsonResult struct {
	value interface{}
	name  string
	kind  changelog.HeadingKind
}

func (rc *jsonResultCollector) Result() (string, error) {
	if len(rc.results) == 0 {
		if rc.collection {
			return "[]", nil
		}
		return "", nil
	}
	if rc.results[0].value == nil {
		return "{}", nil
	}
	if result, ok := (rc.results[0].value).(string); ok {
		return result, nil
	}

	jsonString, err := json.Marshal(rc.results[0].value)
	if err != nil {
		return "", fmt.Errorf("marshal query result: %w", err)
	}
	return string(jsonString), nil
}

func (rc *jsonResultCollector) Open(heading changelog.Heading) {
	opened := jsonResult{kind: heading.Kind()}
	rc.results = append(rc.results, opened)
}

func (rc *jsonResultCollector) Close(_ changelog.Heading) {
	i := len(rc.results) - 1
	if i == -1 {
		return
	}

	newValue := rc.results[i].value
	if newValue == nil {
		return
	}

	if i == 0 {
		if _, ok := newValue.([]interface{}); !ok && rc.collection {
			rc.results[0] = jsonResult{value: []interface{}{newValue}}
		}
		return
	}
	rc.results = rc.results[:i]
	i--

	if _, ok := (rc.results[i].value).([]interface{}); ok && rc.collection {
		rc.results[i].value = append((rc.results[i].value).([]interface{}), newValue)
		return
	}

	result, _ := (rc.results[i].value).(map[string]interface{})
	collection, _ := result[rc.results[i].name].([]interface{})
	result[rc.results[i].name] = append(collection, newValue)
}

func (rc *jsonResultCollector) SetCollection() {
	rc.collection = true
}

func (rc *jsonResultCollector) Set(value string) {
	rc.SetValue(value)
}

func (rc *jsonResultCollector) SetValue(value any) {
	if len(rc.results) == 0 {
		rc.results = append(rc.results, jsonResult{value: value})
	} else {
		rc.results[len(rc.results)-1].value = value
	}
}

func (rc *jsonResultCollector) SetField(name string, value string) {
	i := len(rc.results) - 1
	if rc.results[i].value == nil {
		rc.results[i].value = make(map[string]interface{})
	}
	result, _ := (rc.results[i].value).(map[string]interface{})
	result[name] = value
}

func (rc *jsonResultCollector) Array(name string) {
	i := len(rc.results) - 1
	if rc.results[i].value == nil {
		rc.results[i].value = make(map[string]interface{})
	}
	result, _ := (rc.results[i].value).(map[string]interface{})
	result[name] = make([]interface{}, 0)
	rc.results[i].name = name
}
