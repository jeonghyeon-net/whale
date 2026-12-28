package bash

import "fmt"

func (j *job) notice(maxBytes int) string {
	head := fmt.Sprintf("background job %s (bash: %s) finished %s", j.id, j.label, j.outcome.statusLine())
	inline := head + ". No new output."
	if output := j.output.peek(); output != "" {
		inline = head + ". Output:\n" + output
	}
	if len(inline) > maxBytes {
		return head + ". Read its output with job_output."
	}
	j.output.take()
	return inline
}
