package openai_responses

// Event는 스트리밍 조각이다. Type에 따라 채워지는 칸이 다르다.
type Event struct {
	Type        string `json:"type"`
	OutputIndex int    `json:"output_index"`

	Delta    string   `json:"delta"`    // response.*.delta
	Item     Item     `json:"item"`     // response.output_item.added, done
	Response Response `json:"response"` // response.completed, incomplete, failed
	Error             // error
}
