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
		{name: "json string map rejected", input: "---\nclq:\n  changemap: '" + customMap + "'\n---\n" + customBody, code: 1, errorContains: "invalid front matter change map"},
		{name: "structured yaml map", input: "---\nclq:\n  changemap:\n    - name: Fixed\n      increment: patch\n    - name: Added\n      increment: minor\n---\n# Change log\n## [Unreleased]\n### Added\n- feature\n## [1.0.0] - 2020-06-20\n### Fixed\n- fix\n", args: []string{"-nextVersion"}, output: "1.1.0\n"},
		{name: "structured yaml map cli override", input: "---\nclq:\n  changemap:\n    - name: Custom\n      increment: major\n---\n# Change log\n## [Unreleased]\n### Fixed\n- feature\n## [1.0.0] - 2020-06-20\n### Fixed\n- fix\n", args: []string{"-changeMap", "internal/changelog/testdata/patch_only.json", "-nextVersion"}, output: "1.0.1\n"},
		{name: "toml settings", input: "+++\n[clq]\nchangemap = [{ name = 'Custom', increment = 'patch' }]\nreleaseWithUnreleased = true\noutput = 'md'\n+++\n" + customBody, args: []string{"-release", "-query", "releases[0].changes[]/"}, output: "### Custom\n- fix\n"},
		{name: "toml json string map rejected", input: "+++\n[clq]\nchangemap = '" + customMap + "'\n+++\n" + customBody, code: 1, errorContains: "invalid front matter change map"},
		{name: "explicit map overrides invalid content", input: "---\nclq:\n  changemap: invalid\n---\n" + body, args: []string{"-changeMap", "internal/changelog/testdata/patch_only.json"}},
		{name: "explicit empty map uses default", input: "---\nclq:\n  changemap: invalid\n---\n" + body, args: []string{"-changeMap", ""}},
		{name: "embedded map replaces default", input: "---\nclq:\n  changemap:\n    - name: Custom\n      increment: patch\n---\n" + body, code: 1, errorContains: "Unknown change heading"},
		{name: "invalid map", input: "---\nclq:\n  changemap: invalid\n---\n" + body, code: 1, errorContains: "invalid front matter change map"},
		{name: "null map entry", input: "---\nclq:\n  changemap: [null]\n---\n" + body, code: 1, errorContains: "invalid null change kind"},
		{name: "invalid yaml", input: "---\nclq:\n  output: [\n---\n" + body, code: 1, errorContains: "invalid front matter"},
		{name: "invalid type", input: "---\nclq:\n  releaseWithUnreleased: not-a-boolean\n---\n" + body, code: 1, errorContains: "invalid front matter"},
		{name: "release allowed", input: "---\nclq:\n  releaseWithUnreleased: true\n---\n" + body, args: []string{"-release"}},
		{name: "release denied", input: "---\nclq:\n  releaseWithUnreleased: false\n---\n" + body, args: []string{"-release"}, code: 1, errorContains: "not supported in release mode"},
		{name: "release still checks duplicates", input: "---\nclq:\n  releaseWithUnreleased: true\n---\n" + body + "## [Unreleased]\n### Fixed\n- other\n", args: []string{"-release"}, code: 1, errorContains: "Multiple \"[Unreleased]\""},
		{name: "markdown output", input: "---\nclq:\n  output: md\n---\n" + body, args: []string{"-query", "releases[0].changes[]/"}, output: "### Fixed\n- fix\n"},
		{name: "explicit output overrides", input: "---\nclq:\n  output: md\n---\n" + body, args: []string{"-output", "json", "-query", "releases[0].changes[]/"}, output: "[{\"descriptions\":[\"fix\"],\"title\":\"Fixed\"}]\n"},
		{name: "invalid output", input: "---\nclq:\n  output: ascii\n---\n" + body, code: 1, errorContains: "unrecognized output format"},
		{name: "override invalid output", input: "---\nclq:\n  output: ascii\n---\n" + body, args: []string{"-output", "json"}},
		{name: "dynamic front matter query", input: "---\nclq:\n  custom:\n    arbitrary: value\n---\n" + body, args: []string{"-query", "frontmatter.clq.custom.arbitrary"}, output: "value\n"},
		{name: "custom front matter query", input: "---\ncustom:\n    arbitrary: value\n---\n" + body, args: []string{"-query", "frontmatter.custom.arbitrary"}, output: "value\n"},
		{name: "missing front matter query", input: "---\nclq:\n  custom: {}\n---\n" + body, args: []string{"-query", "frontmatter.clq.custom.arbitrary"}, output: ""},
		{name: "front matter setting query", input: "---\nclq:\n  output: md\n---\n" + body, args: []string{"-query", "frontmatter.clq.output"}, output: "md\n"},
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

func TestFrontMatterPerDocument(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "first.md")
	second := filepath.Join(dir, "second.md")
	require.NoError(t, os.WriteFile(first, []byte("---\nclq:\n  output: md\n  changemap:\n    - name: Custom\n      increment: patch\n  releaseWithUnreleased: true\n---\n# First\n## [Unreleased]\n### Custom\n- first\n"), 0600))
	require.NoError(t, os.WriteFile(second, []byte("# Second\n## [1.0.0] - 2020-06-20\n### Fixed\n- second\n"), 0600))
	var stdout, stderr strings.Builder
	clq := &Clq{stdout: &stdout, stderr: &stderr}
	require.Equal(t, 0, clq.entryPoint("clq", "-release", "-query", "releases[0].changes[]/", first, second))
	require.Equal(t, "✅ "+first+": ### Custom\n- first\n✅ "+second+": [{\"descriptions\":[\"second\"],\"title\":\"Fixed\"}]\n", stdout.String())
	require.Empty(t, stderr.String())
}

func TestReleaseUnreleasedOptions(t *testing.T) {
	const body = "# Change log\n## [Unreleased]\n### Fixed\n- fix\n"
	const allow = "---\nclq:\n  releaseWithUnreleased: true\n---\n"
	const deny = "---\nclq:\n  releaseWithUnreleased: false\n---\n"
	tests := []struct {
		name, input, errorContains string
		args                       []string
		code                       int
	}{
		{name: "default denies", input: body, args: []string{"-release"}, code: 1, errorContains: "not supported in release mode"},
		{name: "front matter allows", input: allow + body, args: []string{"-release"}},
		{name: "front matter denies", input: deny + body, args: []string{"-release"}, code: 1, errorContains: "not supported in release mode"},
		{name: "allow without front matter", input: body, args: []string{"-release", "-releaseWithUnreleased"}},
		{name: "allow overrides false", input: deny + body, args: []string{"-release", "-releaseWithUnreleased"}},
		{name: "deny without front matter", input: body, args: []string{"-release", "-releaseWithoutUnreleased"}, code: 1, errorContains: "not supported in release mode"},
		{name: "deny overrides true", input: allow + body, args: []string{"-release", "-releaseWithoutUnreleased"}, code: 1, errorContains: "not supported in release mode"},
		{name: "allow requires release", input: body, args: []string{"-releaseWithUnreleased"}, code: 2, errorContains: "require -release"},
		{name: "deny requires release", input: body, args: []string{"-releaseWithoutUnreleased"}, code: 2, errorContains: "require -release"},
		{name: "release false rejected", input: body, args: []string{"-release=false", "-releaseWithUnreleased"}, code: 2, errorContains: "require -release"},
		{name: "flags conflict", input: body, args: []string{"-release", "-releaseWithUnreleased", "-releaseWithoutUnreleased"}, code: 2, errorContains: "cannot be used together"},
		{name: "false still counts as present", input: deny + body, args: []string{"-release", "-releaseWithUnreleased=false"}},
		{name: "false flags conflict", input: body, args: []string{"-release", "-releaseWithUnreleased=false", "-releaseWithoutUnreleased"}, code: 2, errorContains: "cannot be used together"},
		{name: "still rejects duplicates", input: body + "## [Unreleased]\n### Fixed\n- other\n", args: []string{"-release", "-releaseWithUnreleased"}, code: 1, errorContains: "Multiple \"[Unreleased]\""},
		{name: "still rejects late unreleased", input: "# Change log\n## [1.0.0] - 2020-06-20\n### Fixed\n- fix\n## [Unreleased]\n### Fixed\n- other\n", args: []string{"-release", "-releaseWithUnreleased"}, code: 1, errorContains: "must come before any release"},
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

func TestReleaseUnreleasedOptionMultipleDocuments(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "first.md")
	second := filepath.Join(dir, "second.md")
	body := "# Change log\n## [Unreleased]\n### Fixed\n- fix\n"
	require.NoError(t, os.WriteFile(first, []byte("---\nclq:\n  releaseWithUnreleased: false\n---\n"+body), 0600))
	require.NoError(t, os.WriteFile(second, []byte("---\nclq:\n  releaseWithUnreleased: true\n---\n"+body), 0600))

	for _, tt := range []struct {
		name, option string
		code         int
		errors       bool
	}{
		{name: "allow all", option: "-releaseWithUnreleased"},
		{name: "deny all", option: "-releaseWithoutUnreleased", code: 1, errors: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr strings.Builder
			clq := &Clq{stdout: &stdout, stderr: &stderr}
			require.Equal(t, tt.code, clq.entryPoint("clq", "-release", tt.option, first, second))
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
