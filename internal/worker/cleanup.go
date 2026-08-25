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
			cleanupCtx := context.Background()
			if e := c.Cleanup(cleanupCtx); e != nil {
				return e
			}
		}
	}
}
