//go:build native

package gui

import (
	"context"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/logger"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Run opens a native OS window hosting the embedded UI. The Wails asset server
// serves index.html from assets and forwards /api/* requests to Server.Handler,
// so the UI is identical to browser mode.
func Run() error { return RunNative() }

// RunNative starts the native window and blocks until it closes.
func RunNative() error {
	s := New(nil)
	var appCtx context.Context
	s.onQuit = func() {
		if appCtx != nil {
			wruntime.Quit(appCtx)
		}
	}
	return wails.Run(&options.App{
		Title:              "enginetoo",
		Width:              460,
		Height:             380,
		DisableResize:      true,
		AssetServer:        &assetserver.Options{Assets: assets, Handler: s.Handler()},
		OnStartup:          func(ctx context.Context) { appCtx = ctx },
		OnBeforeClose:      func(ctx context.Context) bool { s.Stop(); return false },
		LogLevel:           logger.ERROR,
		LogLevelProduction: logger.ERROR,
	})
}
