package step

import (
	"context"
	"time"
)

// Do sleeps briefly while honoring context cancellation. When ctx is
// already cancelled or gets cancelled during the step, it returns ctx.Err()
// instead of reporting success.
func Do(ctx context.Context) error {
	timer := time.NewTimer(50 * time.Millisecond)
	defer timer.Stop()

	select {
	case <-timer.C:
	case <-ctx.Done():
		return ctx.Err()
	}
	return ctx.Err()
}
