package worker

import (
	"context"
	"log/slog"
	"time"
)

type Worker struct{ logger *slog.Logger }

func New(l *slog.Logger) *Worker { return &Worker{logger: l} }
func (w *Worker) Run(ctx context.Context) error {
	t := time.NewTicker(15 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
			w.logger.Debug("worker tick")
		}
	}
}
