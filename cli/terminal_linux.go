package main

import "syscall"

const (
	readModeRequest  = syscall.TCGETS
	writeModeRequest = syscall.TCSETS
)
