package output

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/denisa/clq/internal/changelog"
)

// a mdResultCollector produces a markdown-repesentation of the query result.
type mdResultCollector struct {
	result strings.Builder
	prefix string
}

func (rc *mdResultCollector) Result() string {
	return strings.TrimSuffix(rc.result.String(), "\n")
}

func (rc *mdResultCollector) Open(heading changelog.Heading) {
	rc.prefix = lineStart(heading.Kind())
}

func lineStart(heading changelog.HeadingKind) string {
	switch heading {
	case changelog.ChangeDescription:
		return "- "
	default:
		return ("###"[:(heading + 1)]) + " "
	}
}

func (rc *mdResultCollector) Close(_ changelog.Heading) {
}

func (rc *mdResultCollector) SetCollection() {
}

func (rc *mdResultCollector) Set(value string) {
	rc.result.WriteString(rc.prefix)
	rc.result.WriteString(value)
	rc.result.WriteString("\n")
	rc.prefix = ""
}

func (rc *mdResultCollector) SetValue(value any) {
	if items, ok := collectionValues(value); ok {
		for _, item := range items {
			rc.result.WriteString("- ")
			rc.result.WriteString(valueString(item))
			rc.result.WriteString("\n")
		}
		rc.prefix = ""
		return
	}
	rc.Set(valueString(value))
}

func collectionValues(value any) ([]any, bool) {
	reflected := reflect.ValueOf(value)
	if !reflected.IsValid() || (reflected.Kind() != reflect.Slice && reflected.Kind() != reflect.Array) {
		return nil, false
	}
	items := make([]any, reflected.Len())
	for i := range items {
		items[i] = reflected.Index(i).Interface()
	}
	return items, true
}

func valueString(value any) string {
	if text, ok := value.(string); ok {
		return text
	}
	if value == nil {
		return "null"
	}
	reflected := reflect.ValueOf(value)
	if reflected.Kind() == reflect.Map || reflected.Kind() == reflect.Slice || reflected.Kind() == reflect.Array {
		encoded, err := json.Marshal(value)
		if err == nil {
			return string(encoded)
		}
	}
	return fmt.Sprint(value)
}

func (rc *mdResultCollector) SetField(name string, value string) {
	if name == "title" {
		rc.result.WriteString(rc.prefix)
		rc.result.WriteString(value)
		rc.result.WriteString("\n")
		rc.prefix = ""
	}
}

func (rc *mdResultCollector) Array(_ string) {
}
