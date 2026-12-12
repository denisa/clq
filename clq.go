package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/denisa/clq/internal/changelog"
	"github.com/denisa/clq/internal/config"
	"github.com/denisa/clq/internal/output"
	"github.com/denisa/clq/internal/query"
	"github.com/denisa/clq/internal/validator"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"go.abhg.dev/goldmark/frontmatter"
)

var version string

type documentSettings struct {
	CLQ struct {
		ChangeMap             *string `yaml:"changemap" toml:"changemap"`
		ReleaseWithUnreleased bool    `yaml:"releaseWithUnreleased" toml:"releaseWithUnreleased"`
		Output                *string `yaml:"output" toml:"output"`
	} `yaml:"clq" toml:"clq"`
}

type Clq struct {
	stdin          io.Reader
	stdout, stderr io.Writer
	verbose        bool
	documents      []string
}

func main() {
	clq := &Clq{stdin: os.Stdin, stdout: os.Stdout, stderr: os.Stderr}
	os.Exit(clq.entryPoint(os.Args[0], os.Args[1:]...))
}

func (clq *Clq) entryPoint(name string, arguments ...string) int {
	options := flag.NewFlagSet(name, flag.ContinueOnError)
	options.SetOutput(clq.stderr)
	options.Usage = func() {
		_, _ = fmt.Fprintf(options.Output(), "\nUsage: %s { flags } <path to changelog.md>\n\nOptions are:\n", options.Name())
		options.PrintDefaults()
	}
	var changeMap = options.String("changeMap", "", "Name of a file defining the mapping from change kind to semantic version change")
	var formatName = options.String("output", "json", "Output format, for complex result. One of: json|md")
	var queryString = options.String("query", "", "A query to extract information out of the change log")
	var release = options.Bool("release", false, "Enable release-mode validation")
	options.Bool("releaseWithUnreleased", false, "Allow [Unreleased] in release mode")
	options.Bool("releaseWithoutUnreleased", false, "Disallow [Unreleased] in release mode")
	var nextVersion = options.Bool("nextVersion", false, "Print the version for the [Unreleased] section")
	var showVersion = options.Bool("version", false, "Prints clq version")
	options.BoolVar(&clq.verbose, "with-filename", false, "Always print filename headers with output lines")

	if options.Parse(arguments) != nil {
		return 2
	}

	cliFlags := make(map[string]bool)
	options.Visit(func(f *flag.Flag) { cliFlags[f.Name] = true })
	if cliFlags["releaseWithUnreleased"] && cliFlags["releaseWithoutUnreleased"] {
		clq.error("", fmt.Errorf("-releaseWithUnreleased and -releaseWithoutUnreleased cannot be used together"))
		return 2
	}
	if (cliFlags["releaseWithUnreleased"] || cliFlags["releaseWithoutUnreleased"]) && !*release {
		clq.error("", fmt.Errorf("-releaseWithUnreleased and -releaseWithoutUnreleased require -release"))
		return 2
	}

	if *showVersion {
		_, _ = fmt.Fprintf(clq.stdout, "clq %v\n", version)
		return 0
	}

	if options.NArg() == 0 {
		clq.documents = []string{"-"}
	} else {
		clq.documents = options.Args()
	}

	changeKind, err := changelog.NewChangeKind(*changeMap)
	if err != nil {
		clq.error("", err)
		return 2
	}

	initialFormat, err := output.NewFormat(*formatName)
	if err != nil {
		clq.error("", err)
		return 2
	}
	if _, err := query.NewEngine(*queryString, initialFormat); err != nil {
		clq.error("", err)
		return 2
	}

	md := goldmark.New(goldmark.WithExtensions(&frontmatter.Extender{}))
	var hasError bool
	for _, document := range clq.documents {
		source, err := clq.readInput(document)
		if err != nil {
			clq.error(document, err)
			hasError = true
			continue
		}

		ctx := parser.NewContext()
		doc := md.Parser().Parse(text.NewReader(source), parser.WithContext(ctx))
		var settings documentSettings
		var metadata map[string]any
		if data := frontmatter.Get(ctx); data != nil {
			if err := data.Decode(&metadata); err != nil {
				clq.error(document, fmt.Errorf("invalid front matter: %w", err))
				hasError = true
				continue
			}
			if err := data.Decode(&settings); err != nil {
				clq.error(document, fmt.Errorf("invalid front matter: %w", err))
				hasError = true
				continue
			}
		}

		documentChangeKind := changeKind
		if settings.CLQ.ChangeMap != nil && !cliFlags["changeMap"] {
			documentChangeKind, err = changelog.ParseChangeKind([]byte(*settings.CLQ.ChangeMap))
			if err != nil {
				clq.error(document, fmt.Errorf("invalid front matter change map: %w", err))
				hasError = true
				continue
			}
		}
		documentFormat := *formatName
		if settings.CLQ.Output != nil && !cliFlags["output"] {
			documentFormat = *settings.CLQ.Output
		}
		outputFormat, err := output.NewFormat(documentFormat)
		if err != nil {
			clq.error(document, err)
			hasError = true
			continue
		}

		queryEngine, _ := query.NewEngine(*queryString, outputFormat)
		queryEngine.FrontMatter(metadata)

		allowUnreleased := settings.CLQ.ReleaseWithUnreleased
		if cliFlags["releaseWithUnreleased"] {
			allowUnreleased = true
		} else if cliFlags["releaseWithoutUnreleased"] {
			allowUnreleased = false
		}
		validatorOpts := []config.Option{config.WithRelease(*release && !allowUnreleased), config.WithChangeKind(documentChangeKind)}
		if queryEngine.HasQuery() {
			validatorOpts = append(validatorOpts, config.WithListener(queryEngine))
		}
		cfg := config.NewConfig(validatorOpts...)

		validation := validator.NewValidator(cfg)
		validationEngine := renderer.NewRenderer(
			renderer.WithNodeRenderers(
				util.Prioritized(validation, 1000)))

		var buf bytes.Buffer
		if err := validationEngine.Render(&buf, source, doc); err != nil {
			clq.error(document, err)
			hasError = true
			continue
		}
		if *nextVersion {
			if !validation.FirstReleaseIsUnreleased() {
				clq.error(document, fmt.Errorf("validation error: -nextVersion requires release[0] to be [Unreleased]"))
				hasError = true
				continue
			}
			clq.output(document, validation.NextVersion())
			continue
		}
		clq.output(document, queryEngine.Result())
	}

	if hasError {
		return 1
	}
	return 0
}

func (clq *Clq) readInput(input string) ([]byte, error) {
	if input == "-" {
		return io.ReadAll(clq.stdin)
	}
	return os.ReadFile(input)
}

func (clq *Clq) withFileName() bool {
	return clq.verbose || len(clq.documents) > 1
}

func (clq *Clq) error(document string, err error) {
	var pathErr *os.PathError
	if errors.As(err, &pathErr) {
		_, _ = fmt.Fprintf(clq.stderr, "❗️ %v: %v\n", pathErr.Path, pathErr.Err.Error())
		return
	}

	if clq.withFileName() && document != "" {
		_, _ = fmt.Fprintf(clq.stderr, "❗️ %v: %v\n", document, err)
	} else {
		_, _ = fmt.Fprintf(clq.stderr, "❗️ %v\n", err)
	}
}

func (clq *Clq) output(document string, result string) {
	switch {
	case result == "":
		if clq.verbose {
			_, _ = fmt.Fprintf(clq.stdout, "✅ %v\n", document)
		}
	case clq.withFileName():
		_, _ = fmt.Fprintf(clq.stdout, "✅ %v: %v\n", document, result)
	default:
		_, _ = fmt.Fprintln(clq.stdout, result)
	}
}
