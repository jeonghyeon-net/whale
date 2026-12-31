package session

import (
	"errors"
	"slices"
)

func load(directory string, name fileName, end int64) (*conversation, error) {
	files, err := openLineage(directory, name, end)
	if err != nil {
		return nil, err
	}
	defer files.close()
	loaded := &conversation{}
	from, err := files.loadSummaries(loaded)
	if err != nil {
		return nil, err
	}
	return loaded, files.loadEntries(loaded, from)
}

func (l lineage) loadEntries(target *conversation, from position) error {
	start := 0
	offset := int64(0)
	if from != (position{}) && l.validPosition(from) {
		start = l.index(from.File)
		offset = from.Offset
	}
	var err error
	for _, one := range l[start:] {
		err = errors.Join(err, one.loadInto(target, offset))
		offset = 0
	}
	return err
}

func (l lineage) loadSummaries(target *conversation) (from position, err error) {
	latest, err := l.latestSummary()
	if latest == nil || err != nil {
		return {}, err
	}
	at := latest.summary.Setup
	if at == (position{}) || !l.validPosition(at) {
		target.summaries = nil
		target.forgetReport()
		return {}, nil
	}
	setup, err := l.readAt(at)
	if err != nil || setup.Setup == nil {
		target.summaries = nil
		target.forgetReport()
		return {}, nil
	}
	covered := latest.summary.CoveredUntil
	if covered == (position{}) || !l.validPosition(covered) {
		target.summaries = nil
		target.forgetReport()
		return {}, nil
	}
	target.configure(*setup.Setup, at)
	target.summaries = l.withEarlierSummaries(*latest)
	return covered, nil
}

func (l lineage) withEarlierSummaries(latest placedSummary) []placedSummary {
	chain := []placedSummary{latest}
	seen := map[position]struct{}{latest.at: {}}
	at := latest.summary.PreviousSummary
	for len(chain) < maxSummaryChain && at != (position{}) {
		if _, duplicate := seen[at]; duplicate {
			break
		}
		seen[at] = struct{}{}
		previous, err := l.readAt(at)
		if err != nil || previous.Summary == nil {
			break
		}
		chain = append(chain, placedSummary{summary: *previous.Summary, at: at})
		at = previous.Summary.PreviousSummary
	}
	slices.Reverse(chain)
	return chain
}

func (a ancestor) loadInto(target *conversation, from int64) error {
	if from < 0 {
		return errors.New("negative session log position")
	}
	return scanLines(a.file, from, a.end, func(line []byte, start, end int64) {
		decoded, err := decodeRecord(line)
		if err != nil {
			return
		}
		target.addRecord(decoded, position{File: a.name, Offset: start}, position{File: a.name, Offset: end})
	})
}
