package main

import (
	"context"

	gui "sliver-gui/internal/app"
)

// App is the Wails-bound facade for the application implementation.
type App struct {
	*gui.App
}

func NewApp() *App {
	return &App{App: gui.NewApp()}
}

func (a *App) startup(ctx context.Context) {
	gui.Startup(a.App, ctx)
}

func (a *App) shutdown(ctx context.Context) {
	gui.Shutdown(a.App, ctx)
}
