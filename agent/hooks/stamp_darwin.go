package hooks

import "syscall"

func clearAccessTime(s *syscall.Stat_t) { s.Atimespec = syscall.Timespec{} }
