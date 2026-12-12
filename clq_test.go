package main

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type Scenario struct {
	Platform     string   `json:"platform,omitempty"`
	Title        string   `json:"title,omitempty"`
	Name         string   `json:"name"`
	Result       int      `json:"result"`
	Arguments    []string `json:"arguments,omitempty"`
	Input        string   `json:"input,omitempty"`
	Output       string   `json:"output,omitempty"`
	OutputFormat string   `json:"output_format,omitempty"`
	Error        string   `json:"error,omitempty"`
}

func (s Scenario) name() string {
	var buf strings.Builder
	if s.Title != "" {
		buf.WriteString(s.Title)
	} else {
		buf.WriteString(s.Name)
	}
	if s.Platform != "" {
		buf.WriteString(" (")
		buf.WriteString(s.Platform)
		buf.WriteString(")")
	}
	return buf.String()
}

func TestScenarios(t *testing.T) {
	assertions := assert.New(t)
	file, err := os.Open("testdata/scenarios.json")
	require.NoError(t, err)
	defer closeIgnoreError(file)

	dec := json.NewDecoder(bufio.NewReader(file))

	testFiles := allTestFiles(t)
	var scenarios []Scenario
	for {
		if err := dec.Decode(&scenarios); err == io.EOF {
			break
		}
		require.NoErrorf(t, err, "Error reading %v", file.Name())
		for _, scenario := range scenarios {
			t.Run(scenario.name(), func(t *testing.T) {
				switch scenario.Platform {
				case "skip":
					t.SkipNow()
					return
				case "unix":
					if runtime.GOOS == "windows" {
						t.SkipNow()
						return
					}
				case "windows":
					if runtime.GOOS != "windows" {
						t.SkipNow()
						return
					}
				}
				delete(testFiles, scenario.Name)

				if scenario.Name == "-" {
					scenario.Arguments = append(scenario.Arguments, scenario.Name)
				} else if scenario.Name != "" {
					scenario.Arguments = append(scenario.Arguments, filepath.Join("testdata", scenario.Name))
				}
				scenario.executeClq(assertions)
			})
		}
	}

	if len(testFiles) != 0 {
		var buf strings.Builder
		for val := range testFiles {
			if buf.Len() > 0 {
				buf.WriteString(", ")
			}
			if val, err := json.Marshal(Scenario{Name: val, Result: 999999}); err == nil {
				buf.Write(val)
			}
		}
		require.Failf(t, "Unused test files", "%v", buf.String())
	}
}

func TestValidationOptions(t *testing.T) {
	const body = "# Change log\n## [Unreleased]\n### Fixed\n- fix\n"
	const allow = "---\nclq:\n  releaseWithUnreleased: true\n---\n"
	const deny = "---\nclq:\n  releaseWithUnreleased: false\n---\n"
	tests := []struct {
		name, input, errorContains string
		args                       []string
		code                       int
	}{
		{name: "validation feature", input: body, args: []string{"-validation", "feature"}},
		{name: "validation released", input: body, args: []string{"-validation", "released"}, code: 1, errorContains: "not supported in release mode"},
		{name: "validation unreleased", input: body, args: []string{"-validation", "unreleased"}},
		{name: "validation invalid", input: body, args: []string{"-validation", "invalid"}, code: 2, errorContains: "invalid validation mode"},
		{name: "default feature allows", input: body, args: []string{}},
		{name: "default release denies", input: body, args: []string{"-release"}, code: 1, errorContains: "not supported in release mode"},
		{name: "still rejects duplicates", input: body + "## [Unreleased]\n### Fixed\n- other\n", args: []string{"-validation", "unreleased"}, code: 1, errorContains: "Multiple \"[Unreleased]\""},
		{name: "still rejects late unreleased", input: "# Change log\n## [1.0.0] - 2020-06-20\n### Fixed\n- fix\n## [Unreleased]\n### Fixed\n- other\n", args: []string{"-validation", "unreleased"}, code: 1, errorContains: "must come before any release"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr strings.Builder
			clq := &Clq{stdin: strings.NewReader(tt.input), stdout: &stdout, stderr: &stderr}
			require.Equal(t, tt.code, clq.entryPoint("clq", tt.args...))
			require.Empty(t, stdout.String())
			if tt.errorContains == "" {
				require.Empty(t, stderr.String())
			} else {
				require.Contains(t, stderr.String(), tt.errorContains)
			}
		})
	}
}

func (s Scenario) executeClq(assertions *assert.Assertions) {
	var actualOutput strings.Builder
	var actualErr strings.Builder
	clq := &Clq{stdin: strings.NewReader(s.Input), stdout: &actualOutput, stderr: &actualErr}

	var actualCode = clq.entryPoint("clq", s.Arguments...)

	assertions.Equal(s.Result, actualCode)
	switch s.OutputFormat {
	case "json":
		assertions.JSONEq(s.Output, actualOutput.String())
	default:
		assertions.Equal(s.Output, actualOutput.String())
	}
	assertions.Equal(s.Error, actualErr.String())
}

func allTestFiles(t *testing.T) map[string]bool {
	file, err := os.Open("testdata")
	require.NoError(t, err)
	defer closeIgnoreError(file)

	names, err := file.Readdirnames(0)
	require.NoError(t, err)

	result := make(map[string]bool)
	for _, val := range names {
		if val == "scenarios.json" {
			continue
		}
		result[val] = true
	}
	return result
}

func closeIgnoreError(file *os.File) {
	_ = file.Close()
}
