package mcp

import "syscall"

func totalMemory() int {
	var info syscall.Sysinfo_t
	syscall.Sysinfo(&info)
	return int(info.Totalram) * int(info.Unit)
}
