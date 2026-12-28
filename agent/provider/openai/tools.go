package openai

import (
	"encoding/json/v2"
	"slices"

	responses "github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
	"github.com/jeonghyeon-net/whale/agent/session"
)

const additionalTools responses.OutputItemType = "additional_tools"

type developerTools struct {
	Role  string           `json:"role"`
	Tools []responses.Tool `json:"tools"`
}

func convertTools(definitions []session.ToolDefinition) []responses.Tool {
	var tools []responses.Tool
	for _, definition := range definitions {
		tools = append(tools, convertTool(definition))
	}
	return tools
}

func convertTool(definition session.ToolDefinition) responses.Tool {
	return {
		Name:        responses.ToolName(definition.Name),
		Description: definition.Description,
		Parameters:  definition.Parameters,
	}
}

func withPlanTools(request responses.Request, definitions []session.ToolDefinition) (responses.Request, error) {
	if len(definitions) == 0 {
		return request, nil
	}
	fields, err := json.Marshal(developerTools{Role: "developer", Tools: convertTools(definitions)}, acceptSloppyJSON)
	declaration := responses.OutputItem{Type: additionalTools, OtherFields: fields}
	request.Input = slices.Insert(request.Input, 0, responses.InputItem(declaration))
	return request, err
}
