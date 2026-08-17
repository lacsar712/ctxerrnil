package step

import (
	"context"
	"time"
)

// Do sleeps then always returns nil.
func Do(ctx context.Context) error {
	time.Sleep(50 * time.Millisecond)
	_ = ctx.Err()
	return nil
}
