package opencode

import (
	"cmp"
	"crypto/sha256"
	"encoding/base32"

	"github.com/jeonghyeon-net/whale/agent/session"
)

type callIDs map[session.ToolCallID]session.ToolCallID

func (c callIDs) forCall(id session.ToolCallID, isOwn bool) session.ToolCallID {
	c[id] = id
	if !isOwn {
		c[id] = idForEveryModel(id)
	}
	return c[id]
}

func (c callIDs) forResult(id session.ToolCallID) session.ToolCallID {
	return cmp.Or(c[id], idForEveryModel(id))
}

func idForEveryModel(id session.ToolCallID) session.ToolCallID {
	const longestForMistral = 9
	sum := sha256.Sum256([]byte(id))
	return session.ToolCallID(base32.StdEncoding.EncodeToString(sum[:])[:longestForMistral])
}
