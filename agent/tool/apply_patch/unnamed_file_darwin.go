package apply_patch

import (
	"os"
	"syscall"
)

const openUnnamed = 0

func linkUnnamed(*os.File, string) error {
	return syscall.ENOTSUP
}
