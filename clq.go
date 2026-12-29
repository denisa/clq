package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/denisa/clq/internal/config"
	"github.com/denisa/clq/internal/output"
	"github.com/denisa/clq/internal/query"
	"github.com/denisa/clq/internal/settings"
	"github.com/denisa/clq/internal/validator"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"go.abhg.dev/goldmark/frontmatter"
)

var version string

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
	options, err := settings.Parse(name, arguments, clq.stderr)
	if err != nil {
		return 2
	}
	if err := options.Validate(); err != nil {
		clq.error("", err)
		return 2
	}

	if options.ShowVersion {
		_, _ = fmt.Fprintf(clq.stdout, "clq %v\n", version)
		return 0
	}

	clq.verbose = options.WithFilename
	clq.documents = options.Documents

	changeKind, err := options.ChangeKind()
	if err != nil {
		clq.error("", err)
		return 2
	}

	var hasError bool
	for _, document := range clq.documents {
		outputFormat, err := output.NewFormat(options.Format)
		if err != nil {
			clq.error("", err)
			return 2
		}
		if _, err := query.NewEngine(options.Query, outputFormat); err != nil {
			clq.error("", err)
			return 2
		}

		md := goldmark.New(goldmark.WithExtensions(&frontmatter.Extender{}))

		source, err := clq.readInput(document)
		if err != nil {
			clq.error(document, err)
			hasError = true
			continue
		}

		ctx := parser.NewContext()
		doc := md.Parser().Parse(text.NewReader(source), parser.WithContext(ctx))
		var frontMatter settings.FrontMatter
		var metadata map[string]any
		if data := frontmatter.Get(ctx); data != nil {
			frontMatter, metadata, err = settings.DecodeFrontMatter(data)
			if err != nil {
				clq.error(document, err)
				hasError = true
				continue
			}
		}

		documentSettings, err := options.Resolve(frontMatter, changeKind)
		if err != nil {
			clq.error(document, err)
			hasError = true
			continue
		}

		queryEngine, _ := query.NewEngine(options.Query, outputFormat)
		queryEngine.FrontMatter(metadata)

		validatorOpts := []config.Option{config.WithRelease(documentSettings.Release), config.WithAllowUnreleased(documentSettings.AllowUnreleased), config.WithChangeKind(documentSettings.ChangeKind)}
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
		if options.NextVersion {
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
