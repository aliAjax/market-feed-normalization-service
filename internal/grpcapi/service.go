package grpcapi

import (
	"context"
	"github.com/aliAjax/market-feed-normalization-service/internal/marketdata"
)

// StreamServer is the transport-neutral contract implemented by a generated
// gRPC adapter in deployments that enable protobuf code generation.
type StreamServer struct{ Hub marketdata.Publisher }
type StreamRequest struct {
	Symbols []string
	Depth   int
}
type StreamSink interface {
	Send(context.Context, marketdata.Event) error
}

func (s *StreamServer) Stream(ctx context.Context, req StreamRequest, sink StreamSink) error {
	ch, cancel, err := s.Hub.Subscribe(ctx, marketdata.Filter{Symbols: req.Symbols, Depth: req.Depth})
	if err != nil {
		return err
	}
	defer cancel()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case event, ok := <-ch:
			if !ok {
				return nil
			}
			if err := sink.Send(ctx, event); err != nil {
				return err
			}
		}
	}
}
