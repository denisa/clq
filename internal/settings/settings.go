package settings

import (
	"flag"
	"fmt"
	"io"

	"github.com/denisa/clq/internal/changelog"
)

type FrontMatter struct {
	CLQ struct {
		ChangeMap  any    `yaml:"changeMap" toml:"changeMap"`
		Validation string `yaml:"validation" toml:"validation"`
	} `yaml:"clq" toml:"clq"`
}

type Options struct {
	ChangeMap    string
	Format       string
	Query        string
	Release      bool
	NextVersion  bool
	Validation   string
	ShowVersion  bool
	WithFilename bool
	Documents    []string

	explicit map[string]bool
}

type Document struct {
	ChangeKind      *changelog.ChangeKind
	Release         bool
	AllowUnreleased bool
}

func Parse(name string, arguments []string, output io.Writer) (Options, error) {
	options := flag.NewFlagSet(name, flag.ContinueOnError)
	options.SetOutput(output)
	options.Usage = func() {
		_, _ = fmt.Fprintf(options.Output(), "\nUsage: %s { flags } <path to changelog.md>\n\nOptions are:\n", options.Name())
		options.PrintDefaults()
	}

	var result Options
	options.StringVar(&result.ChangeMap, "changeMap", "", "Name of a file defining the mapping from change kind to semantic version change")
	options.StringVar(&result.Format, "output", "json", "Output format, for complex result. One of: json|md")
	options.StringVar(&result.Query, "query", "", "A query to extract information out of the change log")
	options.BoolVar(&result.Release, "release", false, "Enable release-mode validation")
	options.BoolVar(&result.NextVersion, "nextVersion", false, "Print the version for the [Unreleased] section, or release[0]'s version if released (prefer -query next_version)")
	options.StringVar(&result.Validation, "validation", "", "Validation mode. One of: feature|released|unreleased")
	options.BoolVar(&result.ShowVersion, "version", false, "Prints clq version")
	options.BoolVar(&result.WithFilename, "with-filename", false, "Always print filename headers with output lines")

	if err := options.Parse(arguments); err != nil {
		return Options{}, err
	}
	result.explicit = make(map[string]bool)
	options.Visit(func(option *flag.Flag) { result.explicit[option.Name] = true })
	if options.NArg() == 0 {
		result.Documents = []string{"-"}
	} else {
		result.Documents = options.Args()
	}
	return result, nil
}

func (o *Options) Validate() error {
	if o.NextVersion {
		if o.Query != "" {
			return fmt.Errorf("-nextVersion cannot be used with -query")
		}
		o.Query = "next_version"
	}
	if o.explicit["validation"] {
		_, _, err := ValidationMode(o.Validation)
		return err
	}
	return nil
}

func (o Options) OutputFormat() string {
	if o.NextVersion {
		return "json"
	}
	return o.Format
}

func (o Options) ChangeKind() (*changelog.ChangeKind, error) {
	return changelog.NewChangeKind(o.ChangeMap)
}

func (o Options) Resolve(frontMatter FrontMatter, defaultChangeKind *changelog.ChangeKind) (Document, error) {
	if frontMatter.CLQ.Validation != "" {
		if _, _, err := ValidationMode(frontMatter.CLQ.Validation); err != nil {
			return Document{}, fmt.Errorf("invalid front matter: %w", err)
		}
	}

	changeKind := defaultChangeKind
	if frontMatter.CLQ.ChangeMap != nil && !o.explicit["changeMap"] {
		var err error
		changeKind, err = changelog.ParseChangeKindValue(frontMatter.CLQ.ChangeMap)
		if err != nil {
			return Document{}, fmt.Errorf("invalid front matter change map: %w", err)
		}
	}

	release := o.Release
	allowUnreleased := false
	if frontMatter.CLQ.Validation != "" {
		release, allowUnreleased, _ = ValidationMode(frontMatter.CLQ.Validation)
	}
	if o.explicit["validation"] {
		release, allowUnreleased, _ = ValidationMode(o.Validation)
	} else if o.explicit["release"] {
		release = o.Release
	}

	return Document{ChangeKind: changeKind, Release: release, AllowUnreleased: allowUnreleased}, nil
}

func DecodeFrontMatter(data interface{ Decode(any) error }) (FrontMatter, map[string]any, error) {
	var frontMatter FrontMatter
	if err := data.Decode(&frontMatter); err != nil {
		return FrontMatter{}, nil, fmt.Errorf("invalid front matter: %w", err)
	}
	var metadata map[string]any
	_ = data.Decode(&metadata)
	return frontMatter, metadata, nil
}

func ValidationMode(mode string) (release, allowUnreleased bool, err error) {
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
