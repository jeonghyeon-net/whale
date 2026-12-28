package ollama

import (
	"strings"

	protocol "github.com/jeonghyeon-net/whale/agent/protocol/openai_chat_completions"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type chatMessages struct {
	model     *Model
	messages  []protocol.Message
	toolFiles []protocol.UserContent
}

func (m *Model) chatMessages(context session.Context) []protocol.Message {
	chat := chatMessages{model: m}
	if context.Setup.System != "" {
		chat.messages = append(chat.messages, protocol.SystemMessage{Content: context.Setup.System})
	}
	for _, message := range context.Messages {
		chat.add(message)
	}
	chat.addToolFiles()
	return chat.messages
}

func (c *chatMessages) add(message session.Message) {
	if result, ok := message.(session.ToolResult); ok {
		c.addToolResult(result)
		return
	}
	c.addToolFiles()
	switch message := message.(type) {
	case session.UserMessage:
		c.messages = append(c.messages, protocol.UserMessage{Content: c.model.userContent(message.Content)})
	case session.AssistantMessage:
		c.messages = append(c.messages, c.model.assistantMessage(message))
	}
}

func (c *chatMessages) addToolResult(result session.ToolResult) {
	var texts []string
	for _, part := range result.Content {
		texts = append(texts, c.model.text(part))
		c.toolFiles = append(c.toolFiles, c.model.images(part.File)...)
	}
	c.messages = append(c.messages, protocol.ToolMessage{
		ToolCallID: protocol.ToolCallID(result.CallID),
		Content:    strings.Join(texts, "\n"),
	})
}

func (c *chatMessages) addToolFiles() {
	if len(c.toolFiles) == 0 {
		return
	}
	introduction := protocol.TextContent{Text: "[files returned by the tool calls above]"}
	content := append([]protocol.UserContent{introduction}, c.toolFiles...)
	c.messages = append(c.messages, protocol.UserMessage{Content: content})
	c.toolFiles = nil
}

func (m *Model) assistantMessage(message session.AssistantMessage) protocol.AssistantMessage {
	converted := protocol.AssistantMessage{Content: message.Text, ToolCalls: protocolToolCalls(message.ToolCalls)}
	if message.Model == m.choice.ID {
		converted.Reasoning = message.Reasoning
	}
	return converted
}
