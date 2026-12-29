package mcp

import "context"

func (p *process) notify(_ context.Context, notice request) {
	p.send(encode(notice))
}

func (p *process) exchange(ctx context.Context, asked request) (message, error) {
	waiting := question{answer: make(chan message, 1), alive: asked.alive}
	p.remember(asked.ID, waiting)
	defer p.forget(asked.ID)
	line := encode(asked)
	if ctx.Err() != nil {
		return {}, context.Cause(ctx)
	}
	p.send(line)
	select {
	case answer := <-waiting.answer:
		return answer, nil
	case <-ctx.Done():
		return {}, context.Cause(ctx)
	case <-p.alive.Done():
		return p.lastAnswer(waiting)
	}
}

func (p *process) lastAnswer(waiting question) (message, error) {
	select {
	case answer := <-waiting.answer:
		return answer, nil
	default:
		return {}, context.Cause(p.alive)
	}
}

func (p *process) remember(id requestID, waiting question) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.questions[id] = waiting
}

func (p *process) forget(id requestID) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	delete(p.questions, id)
}

func (p *process) find(id requestID) (question, bool) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	waiting, found := p.questions[id]
	return waiting, found
}

func (p *process) receive(line []byte) {
	received, err := decodeMessage(line)
	if err != nil {
		return
	}
	if received.isRequest() {
		p.send(encode(received.reply()))
		return
	}
	if waiting, found := p.find(toRequestID(received.Params.ProgressToken)); found {
		waiting.alive()
	}
	if waiting, found := p.find(toRequestID(received.ID)); found {
		waiting.settle(received)
	}
}

func (q question) settle(answer message) {
	select {
	case q.answer <- answer:
	default:
	}
}
