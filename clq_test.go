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

func TestFrontMatterSettings(t *testing.T) {
	const body = "# Change log\n## [Unreleased]\n### Fixed\n- fix\n"
	const customBody = "# Change log\n## [Unreleased]\n### Custom\n- fix\n"
	const customMap = `[{"name":"Custom","increment":"patch"}]`
	tests := []struct {
		name, input, output, errorContains string
		args                               []string
		code                               int
	}{
		{name: "json string map rejected", input: "---\nclq:\n  changeMap: '" + customMap + "'\n---\n" + customBody, code: 1, errorContains: "invalid front matter change map"},
		{name: "structured yaml map", input: "---\nclq:\n  changeMap:\n    - name: Fixed\n      increment: patch\n    - name: Added\n      increment: minor\n---\n# Change log\n## [Unreleased]\n### Added\n- feature\n## [1.0.0] - 2020-06-20\n### Fixed\n- fix\n", args: []string{"-nextVersion"}, output: "1.1.0\n"},
		{name: "structured yaml map cli override", input: "---\nclq:\n  changeMap:\n    - name: Custom\n      increment: major\n---\n# Change log\n## [Unreleased]\n### Fixed\n- feature\n## [1.0.0] - 2020-06-20\n### Fixed\n- fix\n", args: []string{"-changeMap", "internal/changelog/testdata/patch_only.json", "-nextVersion"}, output: "1.0.1\n"},
		{name: "toml settings", input: "+++\n[clq]\nchangeMap = [{ name = 'Custom', increment = 'patch' }]\nvalidation = 'unreleased'\n+++\n" + customBody, args: []string{"-release", "-output", "md", "-query", "releases[0].changes[]/"}, output: "### Custom\n- fix\n"},
		{name: "toml json string map rejected", input: "+++\n[clq]\nchangeMap = '" + customMap + "'\n+++\n" + customBody, code: 1, errorContains: "invalid front matter change map"},
		{name: "explicit map overrides invalid content", input: "---\nclq:\n  changeMap: invalid\n---\n" + body, args: []string{"-changeMap", "internal/changelog/testdata/patch_only.json"}},
		{name: "explicit empty map uses default", input: "---\nclq:\n  changeMap: invalid\n---\n" + body, args: []string{"-changeMap", ""}},
		{name: "embedded map replaces default", input: "---\nclq:\n  changeMap:\n    - name: Custom\n      increment: patch\n---\n" + body, code: 1, errorContains: "Unknown change heading"},
		{name: "invalid map", input: "---\nclq:\n  changeMap: invalid\n---\n" + body, code: 1, errorContains: "invalid front matter change map"},
		{name: "null map entry", input: "---\nclq:\n  changeMap: [null]\n---\n" + body, code: 1, errorContains: "invalid null change kind"},
		{name: "invalid yaml", input: "---\nclq:\n  validation:\n   -\n---\n" + body, code: 1, errorContains: "invalid front matter"},
		{name: "invalid type", input: "---\nclq:\n  validation: not-a-mode\n---\n" + body, code: 1, errorContains: "invalid front matter"},
		{name: "validation metadata ignored without release", input: "---\nclq:\n  validation: released\n---\n" + body},
		{name: "release allowed", input: "---\nclq:\n  validation: unreleased\n---\n" + body, args: []string{"-release"}},
		{name: "release denied", input: "---\nclq:\n  validation: released\n---\n" + body, args: []string{"-release"}, code: 1, errorContains: "not supported in release mode"},
		{name: "release still checks duplicates", input: "---\nclq:\n  validation: unreleased\n---\n" + body + "## [Unreleased]\n### Fixed\n- other\n", args: []string{"-release"}, code: 1, errorContains: "Multiple \"[Unreleased]\""},
		{name: "dynamic front matter query", input: "---\nclq:\n  custom:\n    arbitrary: value\n---\n" + body, args: []string{"-query", "frontmatter.clq.custom.arbitrary"}, output: "value\n"},
		{name: "custom front matter query", input: "---\ncustom:\n    arbitrary: value\n---\n" + body, args: []string{"-query", "frontmatter.custom.arbitrary"}, output: "value\n"},
		{name: "missing front matter query", input: "---\nclq:\n  custom: {}\n---\n" + body, args: []string{"-query", "frontmatter.clq.custom.arbitrary"}, output: ""},
		{name: "front matter setting query", input: "---\nclq:\n  validation: unreleased\n---\n" + body, args: []string{"-query", "frontmatter.clq.validation"}, output: "unreleased\n"},
		{name: "yaml front matter collection query", input: "---\nitems:\n  - name: first\n  - name: second\n---\n" + body, args: []string{"-query", "frontmatter.items[].name"}, output: `["first","second"]` + "\n"},
		{name: "yaml front matter multiline list item markdown", input: "---\nitems:\n  - |-\n    first\n\n    second\n  - third\n---\n" + body, args: []string{"-output", "md", "-query", "frontmatter.items[]"}, output: "- first\n\n  second\n- third\n"},
		{name: "toml front matter indexed query", input: "+++\nitems = [{ name = 'first' }, { name = 'second' }]\n+++\n" + body, args: []string{"-query", "frontmatter.items[1].name"}, output: "second\n"},
		{name: "yaml recursive root", input: "---\nproject:\n  name: example\n  tags: [one, two]\n---\n" + body, args: []string{"-query", "frontmatter/"}, output: `{"project":{"name":"example","tags":["one","two"]}}` + "\n"},
		{name: "yaml recursive collection", input: "---\nitems:\n  - name: first\n    tags: [one, two]\n---\n" + body, args: []string{"-query", "frontmatter.items[]/"}, output: `[{"name":"first","tags":["one","two"]}]` + "\n"},
		{name: "toml recursive collection", input: "+++\nitems = [{ name = 'first', tags = ['one', 'two'] }]\n+++\n" + body, args: []string{"-query", "frontmatter.items[0]/"}, output: `{"name":"first","tags":["one","two"]}` + "\n"},
		{name: "toml non-finite front matter value", input: "+++\nreading = inf\n+++\n" + body, args: []string{"-query", "frontmatter/"}, code: 1, errorContains: "marshal query result"},
		{name: "toml non-finite front matter value markdown", input: "+++\nreading = inf\n+++\n" + body, args: []string{"-query", "frontmatter/", "-output", "md"}, code: 1, errorContains: "marshal query result"},
		{name: "recursive missing frontmatter", input: body, args: []string{"-query", "frontmatter/"}},
		{name: "unrelated metadata", input: "---\ntitle: example\n---\n" + body},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr strings.Builder
			clq := &Clq{stdin: strings.NewReader(tt.input), stdout: &stdout, stderr: &stderr}
			require.Equal(t, tt.code, clq.entryPoint("clq", tt.args...))
			require.Equal(t, tt.output, stdout.String())
			if tt.errorContains == "" {
				require.Empty(t, stderr.String())
			} else {
				require.Contains(t, stderr.String(), tt.errorContains)
			}
		})
	}
}

func TestNextVersionOutputFormat(t *testing.T) {
	const input = "# Change log\n## [Unreleased]\n### Fixed\n- fix\n## [1.2.3] - 2020-02-29\n### Fixed\n- old fix\n"
	var stdout, stderr strings.Builder
	clq := &Clq{stdin: strings.NewReader(input), stdout: &stdout, stderr: &stderr}

	require.Equal(t, 0, clq.entryPoint("clq", "-nextVersion", "-output", "md"))
	require.Equal(t, "1.2.4\n", stdout.String())
	require.Empty(t, stderr.String())
}

func TestValidationOptions(t *testing.T) {
	const body = "# Change log\n## [Unreleased]\n### Fixed\n- fix\n"
	const allow = "---\nclq:\n  validation: unreleased\n---\n"
	const deny = "---\nclq:\n  validation: released\n---\n"
	tests := []struct {
		name, input, errorContains string
		args                       []string
		code                       int
	}{
		{name: "validation released without release is ignored", input: body, args: []string{"-validation", "released"}},
		{name: "validation unreleased without release is ignored", input: body, args: []string{"-validation", "unreleased"}},
		{name: "validation invalid", input: body, args: []string{"-validation", "invalid"}, code: 2, errorContains: "invalid validation mode"},
		{name: "front matter validation released without release is ignored", input: deny + body},
		{name: "front matter validation unreleased without release is ignored", input: allow + body},
		{name: "front matter validation invalid", input: "---\nclq:\n  validation: invalid\n---\n" + body, code: 1, errorContains: "invalid validation mode"},
		{name: "validation cli overrides front matter to unreleased", input: deny + body, args: []string{"-release", "-validation", "unreleased"}},
		{name: "validation cli overrides front matter to released", input: allow + body, args: []string{"-release", "-validation", "released"}, code: 1, errorContains: "not supported in release mode"},
		{name: "validation mode does not override release false", input: body, args: []string{"-release=false", "-validation", "released"}},
		{name: "default release denies", input: body, args: []string{"-release"}, code: 1, errorContains: "not supported in release mode"},
		{name: "front matter allows", input: allow + body, args: []string{"-release"}},
		{name: "front matter denies", input: deny + body, args: []string{"-release"}, code: 1, errorContains: "not supported in release mode"},
		{name: "still rejects duplicates", input: body + "## [Unreleased]\n### Fixed\n- other\n", args: []string{"-release", "-validation", "unreleased"}, code: 1, errorContains: "Multiple \"[Unreleased]\""},
		{name: "still rejects late unreleased", input: "# Change log\n## [1.0.0] - 2020-06-20\n### Fixed\n- fix\n## [Unreleased]\n### Fixed\n- other\n", args: []string{"-release", "-validation", "unreleased"}, code: 1, errorContains: "must come before any release"},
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

func TestValidationOptionMultipleDocuments(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "first.md")
	second := filepath.Join(dir, "second.md")
	body := "# Change log\n## [Unreleased]\n### Fixed\n- fix\n"
	require.NoError(t, os.WriteFile(first, []byte("---\nclq:\n  validation: released\n---\n"+body), 0600))
	require.NoError(t, os.WriteFile(second, []byte("---\nclq:\n  validation: unreleased\n---\n"+body), 0600))

	for _, tt := range []struct {
		name, mode string
		code       int
		errors     bool
	}{
		{name: "released all", mode: "released", code: 1, errors: true},
		{name: "unreleased all", mode: "unreleased"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr strings.Builder
			clq := &Clq{stdout: &stdout, stderr: &stderr}
			require.Equal(t, tt.code, clq.entryPoint("clq", "-release", "-validation", tt.mode, first, second))
			require.Empty(t, stdout.String())
			if tt.errors {
				require.Contains(t, stderr.String(), first)
				require.Contains(t, stderr.String(), second)
				require.Equal(t, 2, strings.Count(stderr.String(), "not supported in release mode"))
			} else {
				require.Empty(t, stderr.String())
			}
		})
	}
}

func TestFrontMatterSettingsAreIsolatedAcrossDocuments(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "first.md")
	second := filepath.Join(dir, "second.md")
	body := "# Change log\n## [Unreleased]\n### Fixed\n- fix\n"
	require.NoError(t, os.WriteFile(first, []byte("---\nclq:\n  validation: unreleased\n---\n"+body), 0600))
	require.NoError(t, os.WriteFile(second, []byte(body), 0600))

	var stdout, stderr strings.Builder
	clq := &Clq{stdout: &stdout, stderr: &stderr}
	require.Equal(t, 1, clq.entryPoint("clq", "-release", first, second))
	require.Empty(t, stdout.String())
	require.Contains(t, stderr.String(), second)
	require.NotContains(t, stderr.String(), first)
	require.Equal(t, 1, strings.Count(stderr.String(), "not supported in release mode"))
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
