package app

import "context"

func (a *App) Shutdown(_ context.Context) error {
	for _, fn := range a.shutdownFns {
		_ = fn()
	}
	return nil
}
