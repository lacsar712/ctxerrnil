package step_test

import (
	"context"
	"testing"
	"time"
	"example.com/ctxerrnil/internal/step"
)

func TestCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan error, 1)
	go func() { done <- step.Do(ctx) }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("want error")
		}
	case <-time.After(300 * time.Millisecond):
		t.Fatal("timeout")
	}
}
