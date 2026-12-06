//go:build !windows

// LED Control – start-up entry only exists on Windows; elsewhere use the system's own tools.
package main

import (
	"errors"
	"os/exec"
	"runtime"
)

type autostarter struct{}

func (autostarter) supported() bool   { return false }
func (autostarter) enabled() bool     { return false }
func (autostarter) set(on bool) error { return errors.New("only on Windows") }

func openBrowser(url string) {
	cmd := "xdg-open"
	if runtime.GOOS == "darwin" {
		cmd = "open"
	}
	exec.Command(cmd, url).Start()
}
