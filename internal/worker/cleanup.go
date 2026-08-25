package worker

import (
	"context"
	"time"
)

type Cleaner interface{ Cleanup(context.Context) error }

func RunCleanup(ctx context.Context, c Cleaner, interval time.Duration) error {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
			if e := c.Cleanup(ctx); e != nil {
				return e
			}
		}
	}
}
