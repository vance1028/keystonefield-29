package worker

import (
	"context"
	"errors"
	"testing"
	"time"
)

type blockingReconciler struct {
	started chan struct{}
	stopped chan struct{}
	release chan struct{}
}

func (r *blockingReconciler) Reconcile(ctx context.Context, _ time.Time) error {
	close(r.started)
	defer close(r.stopped)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-r.release:
		return nil
	}
}

func TestPeriodicShutdownWaitsForActiveReconciliation(t *testing.T) {
	reconciler := &blockingReconciler{started: make(chan struct{}), stopped: make(chan struct{}), release: make(chan struct{})}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- NewPeriodic(time.Hour, reconciler, nil).Run(ctx) }()
	<-reconciler.started
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("runner error=%v", err)
	}
	select {
	case <-reconciler.stopped:
		return
	default:
		close(reconciler.release)
		<-reconciler.stopped
		t.Fatal("reconciliation outlived scheduler shutdown")
	}
}
