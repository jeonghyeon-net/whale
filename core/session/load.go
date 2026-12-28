package session

import "errors"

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
	var err error
	for _, one := range l[max(l.index(from.File), 0):] {
		err = errors.Join(err, one.loadInto(target, from.Offset))
		from.Offset = 0
	}
	return err
}

func (l lineage) loadSummaries(target *conversation) (from position, err error) {
	latest, err := l.latestSummary()
	if latest == nil || err != nil {
		return {}, err
	}
	setup, err := l.readAt(latest.summary.Setup)
	if err != nil {
		return {}, err
	}
	if setup.Setup != nil {
		target.configure(*setup.Setup, latest.summary.Setup)
	}
	target.summaries, err = l.withEarlierSummaries(*latest)
	return latest.summary.CoveredUntil, err
}

func (l lineage) withEarlierSummaries(latest placedSummary) ([]placedSummary, error) {
	at := latest.summary.PreviousSummary
	if at == (position{}) {
		return []placedSummary{latest}, nil
	}
	previous, err := l.readAt(at)
	if err != nil {
		return nil, err
	}
	if previous.Summary == nil {
		return nil, errors.New("the session log points to a missing summary")
	}
	earlier, err := l.withEarlierSummaries({summary: *previous.Summary, at: at})
	return append(earlier, latest), err
}

func (a ancestor) loadInto(target *conversation, from int64) error {
	records, err := readRecords(a.file, from, a.end)
	if err != nil {
		return err
	}
	for _, read := range records {
		target.addRecord(read.record, position{File: a.name, Offset: read.start}, position{File: a.name, Offset: read.end})
	}
	return nil
}
