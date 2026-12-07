package commands

import (
	"context"
	"time"

	"go.laravel.com/console"

	"app/support/processmonitor"
)

type ProcessMonitor struct{}

func (*ProcessMonitor) Name() string        { return "process:monitor" }
func (*ProcessMonitor) Description() string { return "Keep gocron process workers running" }
func (*ProcessMonitor) LongRunning() bool   { return true }

func (*ProcessMonitor) Run(ctx context.Context, c *console.Console) error {
	c.Success("gocron process monitor started")
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	processmonitor.Tick(ctx)
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			processmonitor.Tick(ctx)
		}
	}
}
