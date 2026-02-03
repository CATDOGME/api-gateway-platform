package bootstrap

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
)

// WithSignalCancel：收到 SIGINT/SIGTERM 取消 ctx

func WithSignalCancel(parent context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(parent)
	ch := make(chan os.Signal, 2)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-ch
		cancel()
	}()
	return ctx, cancel
}

// ServeWithGracefulShutdown：启动 server，ctx 取消后优雅退出

func ServeWithGracefulShutdown(ctx context.Context, lg *zap.Logger, srv *http.Server, grace time.Duration) error {
	if lg == nil {
		lg = zap.NewNop()
	}
	if srv == nil {
		return errors.New("nil http server")
	}
	if grace <= 0 {
		grace = 15 * time.Second
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		lg.Info("shutdown signal received")
		sctx, cancel := context.WithTimeout(context.Background(), grace)
		defer cancel()
		_ = srv.Shutdown(sctx)
		return nil
	case err := <-errCh:
		if err == http.ErrServerClosed {
			return nil
		}
		return err
	}
}
