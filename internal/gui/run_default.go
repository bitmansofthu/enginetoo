//go:build !native

package gui

import "errors"

// Run uses the browser fallback unless built with -tags native.
func Run() error { return RunBrowser() }

// RunNative reports how to enable the native window.
func RunNative() error {
	return errors.New("this build was compiled without native window support; rebuild with -tags native")
}
