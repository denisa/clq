package changelog

import (
	"fmt"
	"regexp"
	"time"

	"github.com/blang/semver/v4"
	semverConstants "github.com/denisa/clq/internal/semver"
)

type Release struct {
	heading
	label   string
	yanked  bool
	date    time.Time
	version semver.Version
}

const semverPattern string = `(?P<semver>\S+)`
const isoDatePattern string = `(?:\s+(?P<date>\d{4}-\d{2}-\d{2}))?`

func (h HeadingsFactory) newRelease(title string) (Heading, error) {
	if matched, _ := regexp.MatchString(`^\[\s*Unreleased\s*]$`, title); matched {
		return Release{heading: heading{title: title, kind: ReleaseHeading}}, nil
	}
	{
		releaseRE := regexp.MustCompile(`^\[\s*` + semverPattern + `\s*\](?P<versionDateSeparator>\s+-)?` + isoDatePattern + `(?:\s+(?P<yanked>\[\s*YANKED\s*]))?` + `(?:\s+(?P<label>.+))?$`)
		if matches := releaseRE.FindStringSubmatch(title); matches != nil {
			groups := releaseRE.SubexpNames()
			index := subexp(groups, "semver")
			if matches[index] == "" {
				return nil, fmt.Errorf("validation error: Version missing for %v", title)
			}
			version, err := semver.Make(matches[index])
			if err != nil {
				return nil, fmt.Errorf("validation error: Illegal version (%v) for %v", err, title)
			}

			index = subexp(groups, "versionDateSeparator")
			if matches[index] == "" {
				return nil, fmt.Errorf("validation error: ` - ` missing between release and date for %v", title)
			}

			index = subexp(groups, "date")
			if matches[index] == "" {
				return nil, fmt.Errorf("validation error: Date missing or not YYYY-MM-DD for %v", title)
			}
			date, err := time.Parse("2006-01-02", matches[index])
			if err != nil {
				return nil, fmt.Errorf("validation error: Illegal date (%v) for %v", err, title)
			}

			return Release{heading: heading{title: title, kind: ReleaseHeading}, date: date, version: version, label: matches[subexp(groups, "label")], yanked: matches[subexp(groups, "yanked")] != ""}, nil
		}
	}
	return nil, fmt.Errorf("validation error: Unknown release header for %q", title)
}

func (h Release) DisplayTitle() string {
	return h.Title()
}
func (h Release) Title() string {
	return h.title
}

func (h Release) Kind() HeadingKind {
	return h.kind
}

func (h Release) String() string {
	return asPath(h.title)
}

// Date returns the release date if this has been released, an empty string otherwise.
func (h Release) Date() string {
	if h.HasBeenReleased() {
		return h.date.Format("2006-01-02")
	}
	return ""
}

// Label returns the optional label of this release.
func (h Release) Label() string {
	return h.label
}

// Version returns the release version if this has been released, an empty string otherwise.
func (h Release) Version() string {
	if h.HasBeenReleased() {
		return h.version.String()
	}
	return ""
}

// IsPrerelease returns true if this release is a pre-release without build number component.
func (h Release) IsPrerelease() bool {
	return h.HasBeenReleased() && len(h.version.Pre) > 0 && len(h.version.Build) == 0
}

// IsRelease returns true if this release is a release without pre-release or build number component.
func (h Release) IsRelease() bool {
	return h.HasBeenReleased() && len(h.version.Pre) == 0 && len(h.version.Build) == 0
}

// HasBeenYanked returns true if this release has been yanked.
func (h Release) HasBeenYanked() bool {
	return h.yanked
}

// HasBeenReleased returns true if this has ever been released
func (h Release) HasBeenReleased() bool {
	return !h.date.IsZero()
}

// ReleaseIs returns true this release is equal to the otherRelease
func (h Release) ReleaseIs(otherRelease semver.Version) bool {
	return h.version.EQ(otherRelease)
}

// NextRelease computes what the next version number should be given a set of changes.
func (h Release) NextRelease(semverIdentifier semverConstants.Identifier) semver.Version {
	switch semverIdentifier {
	case semverConstants.Major:
		return semver.Version{Major: h.version.Major + 1, Minor: 0, Patch: 0}
	case semverConstants.Minor:
		return semver.Version{Major: h.version.Major, Minor: h.version.Minor + 1, Patch: 0}
	case semverConstants.Patch:
		return semver.Version{Major: h.version.Major, Minor: h.version.Minor, Patch: h.version.Patch + 1}
	default:
		return semver.Version{Major: h.version.Major, Minor: h.version.Minor, Patch: h.version.Patch}
	}
}

// IsNewerThan returns an error if this release if not newer than another release.
// A release is newer if it has the same or a more recent date and one its
// version has been incremented.
func (h Release) IsNewerThan(other Release) error {
	if h.date.Before(other.date) {
		if h.version.LT(other.version) {
			return fmt.Errorf("validation error: release %q is a newer release than %q", other.Title(), h.Title())
		}
		return fmt.Errorf("validation error: release %q should be older than %q", other.Title(), h.Title())
	}
	if h.version.LTE(other.version) {
		return fmt.Errorf("validation error: release %q should sort before %q", other.Title(), h.Title())
	}
	return nil
}

func (h Release) IsMajorVersionZero() bool {
	return h.version.Major == 0
}

func subexp(groups []string, groupName string) int {
	for index, name := range groups {
		if name == groupName {
			return index
		}
	}
	panic(fmt.Sprintf("Group `%v` missing from regular expression", groupName))
}
