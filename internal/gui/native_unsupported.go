//go:build !linux || !cgo

package gui

import "errors"

func (a *App) Run() error {
	return errors.New("native shell currently requires Linux, GTK3 and WebKitGTK 4.1; headless mode is available")
}
