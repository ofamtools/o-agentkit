// Package stagger serializes and spaces background helper starts while
// allowing waiting callers to cancel cleanly.
package stagger

import (
	"context"
	"sync"
	"time"
)

// Wait pauses for delay or until ctx is cancelled.
func Wait(ctx context.Context, delay time.Duration) error {
	if delay > 0 {
		timer := time.NewTimer(delay)
		defer timer.Stop()
		select {
		case <-ctx.Done():
		case <-timer.C:
		}
	}
	return ctx.Err()
}

// Gate spaces helper starts so only the caller at the head of the queue needs
// a timer. Finishing a running call never waits for that timer, and every
// waiter can cancel. Strictly encapsulated: zero exported fields.
type Gate struct {
	turn          chan struct{}
	mu            sync.Mutex
	lastStartedAt time.Time
	activeCount   int
}

// New returns a Gate ready to coordinate helper starts.
func New() *Gate {
	return &Gate{turn: make(chan struct{}, 1)}
}

// Start waits until the required spacing since the previous start has elapsed
// (using overlap when callers queued or another call is still active) and
// returns a finish callback that decrements the active count.
func (g *Gate) Start(ctx context.Context, normal, overlap time.Duration) (func(), error) {
	if normal == 0 {
		return func() {}, nil
	}
	queued := false
	select {
	case g.turn <- struct{}{}:
	default:
		queued = true
		select {
		case g.turn <- struct{}{}:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	defer func() { <-g.turn }()

	g.mu.Lock()
	spacing := normal
	if queued || g.activeCount > 0 {
		spacing = overlap
	}
	delay := spacing - time.Since(g.lastStartedAt)
	g.mu.Unlock()
	if err := Wait(ctx, delay); err != nil {
		return nil, err
	}

	g.mu.Lock()
	g.lastStartedAt = time.Now()
	g.activeCount++
	g.mu.Unlock()
	return g.finish, nil
}

func (g *Gate) finish() {
	g.mu.Lock()
	g.activeCount--
	g.mu.Unlock()
}
