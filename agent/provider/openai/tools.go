package openai

import (
	"encoding/json/v2"
	"slices"

	"github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
	"github.com/jeonghyeon-net/whale/agent/session"
)

const additionalTools openai_responses.OutputItemType = "additional_tools"

type developerTools struct {
	Role  string                  `json:"role"`
	Tools []openai_responses.Tool `json:"tools"`
}

func convertTools(definitions []session.ToolDefinition) []openai_responses.Tool {
	var tools []openai_responses.Tool
	for _, definition := range definitions {
		tools = append(tools, convertTool(definition))
	}
	return tools
}

func convertTool(definition session.ToolDefinition) openai_responses.Tool {
	return {
		Name:        openai_responses.ToolName(definition.Name),
		Description: definition.Description,
		Parameters:  definition.Parameters,
	}
}

func withPlanTools(request openai_responses.Request, definitions []session.ToolDefinition) (openai_responses.Request, error) {
	if len(definitions) == 0 {
		return request, nil
	}
	fields, err := json.Marshal(developerTools{Role: "developer", Tools: convertTools(definitions)}, acceptSloppyJSON)
	declaration := openai_responses.OutputItem{Type: additionalTools, OtherFields: fields}
	request.Input = slices.Insert(request.Input, 0, openai_responses.InputItem(declaration))
	return request, err
}
