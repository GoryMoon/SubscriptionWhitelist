package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/actions"
)

// FlushTrafficTicks drains the 3-second coalesced traffic buffer from cache on
// QueueBroadcasts and immediately broadcasts ChannelTrafficTick and
// AdminTrafficTick Reverb events.
type FlushTrafficTicks struct{}

func (FlushTrafficTicks) JobName() string {
	return "sublist.flush_traffic_ticks"
}

func (FlushTrafficTicks) JobOptions() queue.Options {
	return queue.Options{
		Queue:   QueueBroadcasts,
		Tries:   1,
		Timeout: 30 * time.Second,
	}
}

func (FlushTrafficTicks) Handle(ctx context.Context) error {
	_, err := actions.FlushTrafficTicks(ctx)
	return err
}
