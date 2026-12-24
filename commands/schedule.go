package commands

import (
	"context"
	"time"

	"go.laravel.com/schedule"

	"app/jobs"
	"app/models"
)

// Schedule registers Sublist's recurring maintenance and sync jobs in UTC.
// Every task uses OnOneRunner with an explicit Name so multiple SyncDispatcher
// entries and replicas do not collide or double-dispatch.
func Schedule(_ context.Context, s *schedule.Schedule) {
	s.Job(jobs.SyncDispatcher{Option: models.SyncOptionDaily}).
		Name("sync-channels-daily").
		Daily().
		OnOneRunner()

	s.Job(jobs.SyncDispatcher{Option: models.SyncOptionTwiceWeekly}).
		Name("sync-channels-twice-weekly").
		Daily().
		Days(time.Tuesday, time.Friday).
		OnOneRunner()

	s.Job(jobs.SyncDispatcher{Option: models.SyncOptionWeekly}).
		Name("sync-channels-weekly").
		Weekly().
		OnOneRunner()

	s.Job(jobs.SyncMinecraftUuids{}).
		Name("sync-minecraft-uuids").
		Weekly().
		OnOneRunner()

	s.Job(jobs.CleanRequestStats{}).
		Name("clean-request-stats").
		Daily().
		OnOneRunner()
}
