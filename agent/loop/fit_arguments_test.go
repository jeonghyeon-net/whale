package loop

import "testing"

func TestArgumentsAreFittedToTheirTypes(t *testing.T) {
	const schema = `{"type":"object","properties":{"count":{"type":"integer"},"all":{"type":"boolean"},"names":{"type":"array"},"text":{"type":"string"},"share":{"type":"number"},"maybe":{"type":["integer","null"]}}}`
	for given, want := range map[string]string{
		`{"count":"2"}`:                 `{"count":2}`,
		`{"count":5000.0}`:              `{"count":5000}`,
		`{"count":2.5}`:                 `{"count":2.5}`,
		`{"count":9007199254740993}`:    `{"count":9007199254740993}`,
		`{"all":"True"}`:                `{"all":true}`,
		`{"names":"[\"a\"]"}`:           `{"names":["a"]}`,
		`{"share":"0.5"}`:               `{"share":0.5}`,
		`{"text":"2", "all":true}`:      `{"text":"2", "all":true}`,
		`{"count":"two","unknown":"3"}`: `{"count":"two","unknown":"3"}`,
		`{"maybe":"3"}`:                 `{"maybe":"3"}`,
		`not json`:                      `not json`,
	} {
		wantFitted(t, given, schema, want)
	}
}

func wantFitted(t *testing.T, given, schema, want string) {
	t.Helper()
	if got := string(fitArguments([]byte(given), []byte(schema))); got != want {
		t.Errorf("%s became %s, want %s", given, got, want)
	}
}
