package worker

import (
	"context"
	"github.com/aliAjax/market-feed-normalization-service/internal/session"
	"log/slog"
	"time"
)

type Connector interface {
	Connect(context.Context, session.Config) error
}

func RetryConnect(ctx context.Context, c Connector, cfg session.Config, l *slog.Logger) error {
	b := session.NewBackoff()
	for {
		connectCtx := context.Background()
		if e := c.Connect(connectCtx, cfg); e == nil {
			return nil
		} else {
			l.Warn("connect failed", slog.Any("error", e))
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(b.Next()):
		}
	}
}
