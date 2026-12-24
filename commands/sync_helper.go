package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"
	"go.laravel.com/queue"
)

func registerSyncFlag(flags *flag.FlagSet, target *bool) {
	flags.BoolVar(target, "sync", false, "Run the sync immediately in the current process instead of queueing")
}

func dispatchSyncJob(ctx context.Context, c *console.Console, inline bool, job any, inlineMsg, queuedMsg string) error {
	if inline {
		if err := queue.DispatchSync(ctx, job); err != nil {
			return err
		}
		c.Success(inlineMsg)
		return nil
	}

	if _, err := queue.Dispatch(ctx, job); err != nil {
		return err
	}
	c.Success(queuedMsg)
	return nil
}
