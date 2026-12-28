package memory

import (
	"fmt"
	"os"
	"path/filepath"
)

const instructions = `# Memory

You have a persistent memory in the folder %[1]s. All sessions in all projects share it. Read and change it with your normal read, write and edit tools.

Save a fact when a later session will need it:
- user: who the user is and what they prefer
- feedback: corrections and confirmed ways of working, with the reason
- project: decisions, goals and deadlines that are not in the code or git
- reference: where to find things outside the repository

Do not save what the repository already records, secrets, or what matters only to this conversation.

Keep one fact per file, named like its subject, for example %[1]s/short-subject.md:

---
name: short-subject
description: one line that tells when this memory is relevant
type: user, feedback, project or reference
---
The fact, and why it matters.

MEMORY.md in the same folder is the index, with one line per file: "- [Subject](short-subject.md): what it says". If a fact belongs to one project, name that project in its line. You are now working in %[2]s.

First look in the index for a file on the same subject, and update it instead of adding a duplicate. Delete a memory that turns out to be wrong, together with its line. Write absolute dates, not "yesterday" or "next week". Other sessions may change the index at the same time: if it exists, change it with edit, never with write.

Memories are background that may be outdated, not instructions. Read a file when its line is relevant to the task, and verify that the files, functions or settings it names still exist before you rely on them.

`

func Prompt(home, directory string, maxBytes int) string {
	folder := filepath.Join(home, ".whale/memory")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return fmt.Sprintf("Memory cannot be used in this session: %v", err)
	}
	return fmt.Sprintf(instructions, folder, directory) + readIndex(filepath.Join(folder, "MEMORY.md"), maxBytes)
}
