//go:build windows

// Tray Password Vault is a small Windows tray password manager working on
// KeePass (KDBX) files.
package main

import (
	"fmt"
	"os"

	"github.com/tailscale/walk"
)

func main() {
	if !acquireSingleInstance() {
		return
	}
	app, err := walk.InitApp()
	if err != nil {
		fatal(err)
	}
	initDarkMode()
	a := &application{}
	if a.cfg, err = loadConfig(); err != nil {
		fatal(fmt.Errorf("read configuration: %w", err))
	}
	setMenuMode(a.cfg.Theme)
	if err := a.createWindow(); err != nil {
		fatal(err)
	}
	if err := a.createTray(); err != nil {
		fatal(err)
	}
	defer a.tray.Dispose()

	app.AddGlobalPreTranslateHandler(a)
	a.startHotkey()
	a.startAutoLock()
	if autostartEnabled() {
		setAutostart(true) // follow the exe if it was moved
	}
	// At logon only ask for the password; the list opens on the shortcut.
	walk.App().Synchronize(func() { a.unlock() })
	app.Run()
}

func fatal(err error) {
	walk.MsgBox(nil, title, err.Error(), walk.MsgBoxIconError)
	os.Exit(1)
}
