package jobs

// Priority queue names polled by workers as --queue=broadcasts,default,sync.
// Ordering ensures realtime Reverb traffic ticks and interactive user lookups
// are never blocked behind scheduled batch sync bursts.
const (
	// QueueBroadcasts carries queued Reverb broadcast events and FlushTrafficTicks.
	QueueBroadcasts = "broadcasts"
	// QueueDefault carries interactive single-user jobs (SyncUser, SyncMinecraftName).
	QueueDefault = "default"
	// QueueSync carries bulk, scheduled, and maintenance jobs.
	QueueSync = "sync"
)
