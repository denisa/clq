package changelog

import (
	"github.com/denisa/clq/internal/changelog"
	"github.com/denisa/clq/internal/output"
)

func nextVersionQueryFactory(_ string, _ bool, _ []string) (Query, parsedElement, error) {
	return &nextVersionQuery{changes: make(changelog.ChangeMap)}, parsedElement{}, nil
}

// nextVersionQuery computes the version of the next release.
// When release[0] is [Unreleased], it is derived from the kinds of changes in that release and the
// first released entry after it (0.1.0 when there is none); otherwise it is the version of release[0].
type nextVersionQuery struct {
	changeKind   *changelog.ChangeKind
	seenFirst    bool
	inUnreleased bool
	done         bool
	changes      changelog.ChangeMap
}

func (q *nextVersionQuery) setChangeKind(changeKind *changelog.ChangeKind) {
	q.changeKind = changeKind
}

func (q *nextVersionQuery) isCollection() bool {
	return false
}

func (q *nextVersionQuery) Accept(heading changelog.Heading) bool {
	switch heading.(type) {
	case changelog.Introduction, changelog.Release, changelog.Change:
		return true
	}
	return false
}

func (q *nextVersionQuery) Enter(heading changelog.Heading) (bool, project) {
	if q.done {
		return false, nil
	}

	switch h := heading.(type) {
	case changelog.Release:
		switch {
		case !q.seenFirst:
			q.seenFirst = true
			if h.HasBeenReleased() {
				return q.finish(h.Version())
			}
			q.inUnreleased = true
		case q.inUnreleased && h.HasBeenReleased():
			increment, _ := q.changeKind.IncrementFor(q.changes)
			return q.finish(h.NextRelease(increment).String())
		}
	case changelog.Change:
		if q.inUnreleased {
			q.changes[h.Title()] = true
		}
	}
	return false, nil
}

func (q *nextVersionQuery) Exit(heading changelog.Heading) (bool, project) {
	if _, ok := heading.(changelog.Introduction); ok && !q.done && q.inUnreleased {
		return q.finish("0.1.0")
	}
	return false, nil
}

func (q *nextVersionQuery) finish(version string) (bool, project) {
	q.done = true
	return true, func(of output.Format, _ changelog.Heading) { of.Set(version) }
}
