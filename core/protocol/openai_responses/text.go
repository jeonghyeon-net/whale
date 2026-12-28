package openai_responses

type Text struct {
	Format    TextFormat `json:"format,omitzero"`
	Verbosity Verbosity  `json:"verbosity,omitzero"`
}

type TextFormat struct {
	Type   jsonSchemaType `json:"type"`
	Name   string         `json:"name"`
	Schema JSONSchema     `json:"schema"`
	Strict alwaysTrue     `json:"strict"`
}

type Verbosity string

const (
	VerbosityLow    Verbosity = "low"
	VerbosityMedium Verbosity = "medium"
	VerbosityHigh   Verbosity = "high"
)
