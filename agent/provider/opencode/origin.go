package opencode

import (
	"strings"

	responses "github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type origin struct {
	Account accountID `json:"account"`
	Epoch   int       `json:"epoch,omitzero"`
}

func (o offer) lastOrigin(messages []session.Message) origin {
	last, here := origin{}, o.account.id()
	for i := len(messages) - 1; i >= 0 && last.Account != here; i-- {
		last = o.originOf(messages[i])
	}
	if last.Account != here {
		return {Account: here}
	}
	return last
}

func (o offer) originOf(message session.Message) origin {
	assistant, _ := message.(session.AssistantMessage)
	data, _ := readProviderData(assistant, o.model.ID)
	return data.Origin
}

func (o origin) next() origin {
	return {Account: o.Account, Epoch: o.Epoch + 1}
}

func isUnreadableReasoning(failure *responses.Error) bool {
	return failure != nil && strings.Contains(string(failure.Code)+failure.Message, "invalid_encrypted_content")
}
