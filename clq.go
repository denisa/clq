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
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

var version string

func validationMode(mode string) (release, allowUnreleased bool, err error) {
	switch mode {
	case "feature":
		return false, false, nil
	case "released":
		return true, false, nil
	case "unreleased":
		return true, true, nil
	default:
		return false, false, fmt.Errorf("invalid validation mode %q (one of: feature, released, unreleased)", mode)
	}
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
	var nextVersion = options.Bool("nextVersion", false, "Print the version for the [Unreleased] section")
	var validation = options.String("validation", "", "Validation mode. One of: feature|released|unreleased")
	var showVersion = options.Bool("version", false, "Prints clq version")
	options.BoolVar(&clq.verbose, "with-filename", false, "Always print filename headers with output lines")

	if options.Parse(arguments) != nil {
		return 2
	}

	cliFlags := make(map[string]bool)
	options.Visit(func(f *flag.Flag) { cliFlags[f.Name] = true })
	if cliFlags["validation"] {
		if _, _, err := validationMode(*validation); err != nil {
			clq.error("", err)
			return 2
		}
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

	var hasError bool
	for _, document := range clq.documents {
		outputFormat, err := output.NewFormat(*formatName)
		if err != nil {
			clq.error("", err)
			return 2
		}

		queryEngine, err := query.NewEngine(*queryString, outputFormat)
		if err != nil {
			clq.error("", err)
			return 2
		}
		source, err := clq.readInput(document)
		if err != nil {
			clq.error(document, err)
			hasError = true
			continue
		}

		reader := text.NewReader(source)
		doc := goldmark.DefaultParser().Parse(reader)

		documentRelease := *release
		allowUnreleased := false
		if cliFlags["validation"] {
			documentRelease, allowUnreleased, _ = validationMode(*validation)
		} else if cliFlags["release"] {
			documentRelease = *release
		}
		validatorOpts := []config.Option{config.WithRelease(documentRelease), config.WithAllowUnreleased(allowUnreleased), config.WithChangeKind(changeKind)}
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
