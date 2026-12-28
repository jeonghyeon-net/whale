package openai

import (
	"encoding/json/jsontext"
	"strconv"
	"time"
)

const shareOfLifeBeforeRefresh = 0.9

type moment struct{ time.Time }

func (m *moment) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	token, err := decoder.ReadToken()
	if err != nil {
		return err
	}
	if unix, err := strconv.ParseFloat(token.String(), 64); err == nil {
		m.Time = time.Unix(int64(unix), 0)
		return nil
	}
	m.Time, _ = time.Parse(time.RFC3339, token.String())
	return nil
}

func (t tokenAnswer) refreshTime(now time.Time) time.Time {
	planned := now.Add((t.ExpiresIn * shareOfLifeBeforeRefresh).duration())
	earliest, expiry := t.EarliestRefreshAt.UTC(), now.Add(t.ExpiresIn.duration())
	if earliest.After(planned) && earliest.Before(expiry) {
		return earliest
	}
	return planned
}
