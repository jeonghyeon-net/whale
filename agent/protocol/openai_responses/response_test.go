package openai_responses

import "testing"

func TestResponseCutShortPolicy(t *testing.T) {
	cases := map[Response]bool{
		{Status: ResponseCompleted}:  false,
		{Status: ResponseIncomplete}: true,
		{Status: ResponseCompleted, IncompleteDetails: IncompleteDetails{Reason: IncompleteMaxOutputTokens}}: true,
		{Status: ResponseCompleted, IncompleteDetails: IncompleteDetails{Reason: IncompleteContentFilter}}:   true,
	}
	for response, want := range cases {
		if got := response.CutShort(); got != want {
			t.Errorf("%+v: got %v, want %v", response, got, want)
		}
	}
	if !(Response{IncompleteDetails: IncompleteDetails{Reason: IncompleteContentFilter}}).IsContentFilter() {
		t.Fatal("content_filter was not recognized")
	}
}
