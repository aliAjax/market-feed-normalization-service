package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/aliAjax/market-feed-normalization-service/internal/config"
	"github.com/aliAjax/market-feed-normalization-service/internal/httpapi"
	"github.com/aliAjax/market-feed-normalization-service/internal/instrument"
	"github.com/aliAjax/market-feed-normalization-service/internal/marketdata"
	"github.com/aliAjax/market-feed-normalization-service/internal/normalizer"
	"github.com/aliAjax/market-feed-normalization-service/internal/orderbook"
	"github.com/aliAjax/market-feed-normalization-service/internal/platform/logging"
	"github.com/aliAjax/market-feed-normalization-service/internal/session"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.Load()
	logger := logging.New()
	repo := marketdata.NewMemoryRepository()
	ins := instrument.NewRepository()
	src := normalizer.NewSourceRegistry()
	sessions := session.NewManager(session.NewMemoryStore())
	books := orderbook.NewAggregator()
	api := httpapi.New(repo, ins, src, sessions, books, logger)
	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: api.Handler(), ReadTimeout: cfg.ReadTimeout, WriteTimeout: cfg.WriteTimeout}
	fixLn, err := net.Listen("tcp", cfg.FIXAddr)
	if err != nil {
		logger.Error("fix listener", slog.Any("error", err))
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go serveFIX(ctx, fixLn, cfg.MaxMessage, logger)
	go func() {
		logger.Info("http server started", slog.String("addr", cfg.HTTPAddr))
		if e := srv.ListenAndServe(); e != nil && !errors.Is(e, http.ErrServerClosed) {
			logger.Error("http server", slog.Any("error", e))
			os.Exit(1)
		}
	}()
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(shutdownCtx)
	fixLn.Close()
	logger.Info("server stopped")
}
func serveFIX(ctx context.Context, ln net.Listener, max int, logger *slog.Logger) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				return
			default:
				logger.Error("accept", slog.Any("error", err))
				continue
			}
		}
		go handleFIX(ctx, conn, max, logger)
	}
}
func handleFIX(ctx context.Context, c net.Conn, max int, logger *slog.Logger) {
	defer c.Close()
	fmt.Fprint(c, "8=FIX.4.4\x0135=A\x0149=SIM\x0156=NORMALIZER\x0134=1\x0110=000\x01")
	buf := make([]byte, max)
	for {
		c.SetReadDeadline(time.Now().Add(30 * time.Second))
		n, e := c.Read(buf)
		if e != nil {
			return
		}
		logger.Info("fix message", slog.Int("bytes", n))
	}
}
