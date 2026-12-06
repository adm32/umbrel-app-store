// LED Control – "Start with Windows": a small .cmd in the user's Startup folder that starts
// this program minimised, without opening the browser.
package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
)

type autostarter struct{}

func startupFile() (string, error) {
	app := os.Getenv("APPDATA")
	if app == "" {
		return "", errors.New("can't find the Startup folder")
	}
	return filepath.Join(app, `Microsoft\Windows\Start Menu\Programs\Startup\LED Control.cmd`), nil
}

func (autostarter) supported() bool { return true }

func (autostarter) enabled() bool {
	p, err := startupFile()
	if err != nil {
		return false
	}
	_, err = os.Stat(p)
	return err == nil
}

func (autostarter) set(on bool) error {
	p, err := startupFile()
	if err != nil {
		return err
	}
	if !on {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	body := "@echo off\r\nstart \"LED Control\" /min \"" + exe + "\" --no-browser\r\n"
	return os.WriteFile(p, []byte(body), 0o644)
}

func openBrowser(url string) {
	exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}
