package commands

import (
	"context"

	"go.laravel.com/console"

	"app/support/scheduler"
)

type CronWork struct{}

func (*CronWork) Name() string        { return "cron:work" }
func (*CronWork) Description() string { return "Run the gocron dynamic task scheduler" }
func (*CronWork) LongRunning() bool   { return true }

func (*CronWork) Run(ctx context.Context, c *console.Console) error {
	c.Success("gocron scheduler started")
	return scheduler.Default.Start(ctx)
}
