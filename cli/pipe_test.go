package main

import (
	"errors"
	"testing"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
)

func TestOnlyTheLeadDecidesTheExitCode(t *testing.T) {
	var output pipe
	output.show("helper", loop.TurnFinished{Err: errors.New("broken")})
	if output.failure != nil {
		t.Fatal(output.failure)
	}
	output.show(agent.LeadName, loop.TurnFinished{Err: errors.New("broken")})
	if output.failure == nil {
		t.Fatal("the failure of the lead was lost")
	}
}

func TestAnInterruptHasItsOwnExitCode(t *testing.T) {
	want(t, exitCodeOf(errors.Join(errInterrupted, errors.New("closing failed"))), 130)
	want(t, exitCodeOf(errors.New("broken")), 1)
}
