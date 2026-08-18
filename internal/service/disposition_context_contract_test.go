package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"environment-sample-platform/internal/repository"
)

type cancellationRepository struct {
	repository.Repository
}

func (cancellationRepository) DueDispositions(ctx context.Context, _ time.Time, _ int) ([]repository.DispositionInput, error) {
	return nil, ctx.Err()
}

func (cancellationRepository) DueDispositionsDetached(context.Context, time.Time, int) ([]repository.DispositionInput, error) {
	return nil, nil
}

func TestDueDispositionQueryPreservesCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := New(cancellationRepository{}).DueDispositions(ctx, time.Now().UTC(), 10)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error=%v", err)
	}
}
