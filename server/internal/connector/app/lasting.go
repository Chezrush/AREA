package app

import (
	"context"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// lasting is the work that goes on without the call that started it: the refresh
// of a token and the revocation of an access. No interceptor of gRPC watches over
// it any more.
type lasting struct {
	mu      sync.Mutex
	closing bool
	running sync.WaitGroup
	// abandon closes abandoned, when close stops waiting.
	abandoned chan struct{}
	abandon   func()
	logger    *slog.Logger
}

func newLasting(logger *slog.Logger) *lasting {
	abandoned := make(chan struct{})
	return &lasting{abandoned: abandoned, abandon: sync.OnceFunc(func() { close(abandoned) }), logger: logger}
}

// enter keeps the process alive until leave, or until the work given to run ends.
// False: the process is stopping, and no work may start.
func (l *lasting) enter() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closing {
		return false
	}
	l.running.Add(1)
	return true
}

func (l *lasting) leave() { l.running.Done() }

func (l *lasting) isClosing() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.closing
}

// run starts work, for which enter was called, and returns where its error goes.
// work gets the values of ctx, but does not end with it.
func (l *lasting) run(ctx context.Context, name string, work func(context.Context) error) <-chan error {
	done := make(chan error, 1)
	detached, cancel := context.WithCancel(context.WithoutCancel(ctx))
	go func() {
		select {
		case <-l.abandoned:
			cancel()
		case <-detached.Done():
		}
	}()
	go func() {
		defer l.leave()
		defer cancel()
		done <- l.guard(detached, name, work)
	}()
	return done
}

// guard turns a panic into an error: it would stop the process and every call
// in it. Its value may quote a token, so only its type is logged. The stack holds
// no value of a string.
func (l *lasting) guard(ctx context.Context, name string, work func(context.Context) error) (err error) {
	defer func() {
		if value := recover(); value != nil {
			l.logger.ErrorContext(ctx, "panic in background work", slog.String("work", name),
				slog.String("type", fmt.Sprintf("%T", value)), slog.String("stack", string(debug.Stack())))
			err = apperr.New(apperr.ServerInternal, "")
		}
	}()
	return work(ctx)
}

// close lets no more work start and waits for what runs. When ctx ends first, it
// cuts that work short.
func (l *lasting) close(ctx context.Context) {
	l.mu.Lock()
	l.closing = true
	l.mu.Unlock()
	defer l.abandon()
	finished := make(chan struct{})
	go func() {
		l.running.Wait()
		close(finished)
	}()
	select {
	case <-finished:
	case <-ctx.Done():
		l.logger.WarnContext(ctx, "calls to providers still running when the service stopped")
	}
}
