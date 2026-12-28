// Package protocol은 모든 프로토콜과 프로바이더가 함께 쓰는 공용 타입이다.
package protocol

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"iter"
	"strings"
	"time"
)

// Provider는 모델 하나를 호출하고 답변을 조각으로 흘려보낸다.
// 취소는 ctx로 하고, 오류가 나면 그 오류를 마지막으로 끝난다.
type Provider interface {
	Stream(ctx context.Context, req Request) iter.Seq2[Event, error]
}

// Request는 모델 호출 한 번이다. 빈 값은 프로바이더 기본값을 뜻한다.
type Request struct {
	Model     string
	System    string
	Messages  []Message
	Tools     []Tool
	Effort    string // 추론 강도 (low, high 등)
	MaxTokens int
	Session   string // 같은 대화를 묶는 값. 캐시와 라우팅에 쓴다
}

// Tool은 모델에게 알려주는 도구 설명이다.
type Tool struct {
	Name        string
	Description string
	Schema      jsontext.Value // 입력 JSON 스키마
}

type Role string

const (
	User      Role = "user" // 도구 결과도 여기에 담는다
	Assistant Role = "assistant"
)

type Message struct {
	Role  Role
	Parts []Part
}

type Kind string

const (
	Text     Kind = "text"
	Thinking Kind = "thinking"
	Image    Kind = "image"
	Call     Kind = "call"   // 도구 호출. Text는 인자 JSON
	Result   Kind = "result" // 도구 결과. Text와 Data를 함께 담을 수 있다
)

// Part는 메시지를 이루는 한 덩어리이자 스트리밍 조각이다.
type Part struct {
	Kind   Kind
	ID     string // 도구 호출과 결과를 잇는다
	Name   string // 도구 이름
	Text   string
	Data   []byte // 이미지
	MIME   string
	Failed bool           // 도구가 실패했는지
	Opaque jsontext.Value // 프로바이더만 아는 값(추론 서명 등). 같은 모델에 그대로 돌려준다
}

// Event는 스트리밍 조각이다. Usage와 Stop은 끝날 때 한 번만 온다.
type Event struct {
	Part
	Usage Usage
	Stop  Stop
}

// Usage는 토큰 사용량이다. Input에는 캐시 토큰을 넣지 않는다.
type Usage struct {
	Input, CacheRead, CacheWrite, Output int
}

type Stop string

const (
	Done    Stop = "done"
	Length  Stop = "length" // 길이 제한에 잘림. 도구 호출을 실행하면 안 된다
	Refused Stop = "refused"
)

// Error는 프로바이더가 돌려준 오류다.
type Error struct {
	Status  int // HTTP 상태 코드
	Message string
	Wait    time.Duration // 다시 시도하기 전에 기다릴 시간
}

func (e *Error) Error() string { return fmt.Sprintf("%d: %s", e.Status, e.Message) }

// Reply는 다 모은 답변이다.
type Reply struct {
	Message
	Usage Usage
	Stop  Stop
}

// Collect는 조각을 show로 넘기면서 답변 하나로 모은다.
// 중간에 끊기면 그때까지 모은 답변과 오류를 함께 돌려준다.
func Collect(stream iter.Seq2[Event, error], show func(Event)) (Reply, error) {
	reply := Reply{Role: Assistant}
	var texts []*strings.Builder
	var failed error
	for e, err := range stream {
		if err != nil {
			failed = err
			break
		}
		show(e)
		if e.Stop != "" {
			reply.Usage, reply.Stop = e.Usage, e.Stop
		}
		if e.Kind == "" {
			continue
		}
		// 종류와 ID가 같은 덩어리에 잇는다. ID가 없으면 바로 앞 덩어리에만 잇는다.
		last := len(reply.Parts) - 1
		i := last
		for i >= 0 && (reply.Parts[i].Kind != e.Kind || reply.Parts[i].ID != e.ID) {
			i--
		}
		if i < 0 || e.ID == "" && i < last {
			i = last + 1
			reply.Parts = append(reply.Parts, e.Part)
			texts = append(texts, {})
		}
		texts[i].WriteString(e.Text)
		if e.Opaque != nil {
			reply.Parts[i].Opaque = e.Opaque
		}
	}
	for i, t := range texts {
		reply.Parts[i].Text = t.String()
	}
	return reply, failed
}
