// Package campaignlock makes work that changes one campaign's world take
// turns: player turns, DM questions and restarts. It is in-process, which is
// enough while the API is a single instance.
package campaignlock

import (
	"context"
	"sync"
)

var locks sync.Map // campaign ID → chan struct{} of capacity 1

// Acquire waits for the campaign to be free, or for ctx to end. Call release
// when done.
func Acquire(ctx context.Context, campaignID string) (release func(), err error) {
	v, _ := locks.LoadOrStore(campaignID, make(chan struct{}, 1))
	ch := v.(chan struct{})
	select {
	case ch <- struct{}{}:
		return func() { <-ch }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
