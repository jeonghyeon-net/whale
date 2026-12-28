package main

import (
	"os/exec"
	"runtime"
)

func openBrowser(address string) {
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	command := exec.Command(opener, address)
	if command.Start() == nil {
		go command.Wait()
	}
}
