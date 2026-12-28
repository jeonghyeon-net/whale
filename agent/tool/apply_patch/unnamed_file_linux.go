package apply_patch

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

const (
	openUnnamed      = syscall.O_DIRECTORY | 0x400000
	currentDirectory = -100
	followLinks      = 0x400
)

func linkUnnamed(file *os.File, path string) error {
	source, err := syscall.BytePtrFromString(fmt.Sprint("/proc/self/fd/", file.Fd()))
	if err != nil {
		return err
	}
	target, err := syscall.BytePtrFromString(path)
	if err != nil {
		return err
	}
	directory := currentDirectory
	_, _, failure := syscall.Syscall6(syscall.SYS_LINKAT, uintptr(directory), uintptr(unsafe.Pointer(source)), uintptr(directory), uintptr(unsafe.Pointer(target)), followLinks, 0)
	if failure != 0 {
		return &os.PathError{Op: "create", Path: path, Err: failure}
	}
	return nil
}
