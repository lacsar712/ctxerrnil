package step_test

import (
	"context"
	"testing"
	"time"

	"example.com/ctxerrnil/internal/step"
)

// When the context is not cancelled, Do completes and returns nil.
func TestNotCanceledReturnsNil(t *testing.T) {
	ctx := context.Background()
	done := make(chan error, 1)
	go func() { done <- step.Do(ctx) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("want nil, got %v", err)
		}
	case <-time.After(300 * time.Millisecond):
		t.Fatal("timeout")
	}
}

// When the context is cancelled mid-step, Do returns the cancellation error
// instead of nil.
func TestCanceledDuringStep(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- step.Do(ctx) }()
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("want error")
		}
	case <-time.After(300 * time.Millisecond):
		t.Fatal("timeout")
	}
}
