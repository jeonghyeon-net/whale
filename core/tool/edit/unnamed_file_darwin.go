package edit

import (
	"os"
	"syscall"
)

const openUnnamed = 0

func linkUnnamed(*os.File, string) error {
	return syscall.ENOTSUP
}
