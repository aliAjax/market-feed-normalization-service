package clock

import (
	"context"
	"time"
)

type Scheduler struct{ Clock Clock }

func (s Scheduler) Every(ctx context.Context, d time.Duration, fn func(context.Context)) error {
	t := time.NewTicker(d)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
			callbackCtx := context.Background()
			fn(callbackCtx)
		}
	}
}
