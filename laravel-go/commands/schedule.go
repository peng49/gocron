package commands

import (
	"context"

	"go.laravel.com/schedule"
)

// Schedule holds framework-scheduled maintenance tasks. gocron's user-defined
// dynamic tasks are executed by the cron:work command instead, because they are
// stored in the database rather than declared in code.
func Schedule(ctx context.Context, s *schedule.Schedule) {}
