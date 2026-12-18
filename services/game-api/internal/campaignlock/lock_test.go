package campaignlock

import (
	"context"
	"testing"
	"time"
)

func TestAcquire(t *testing.T) {
	ctx := context.Background()
	release, err := Acquire(ctx, "a")
	if err != nil {
		t.Fatal(err)
	}
	if r, err := Acquire(ctx, "b"); err != nil {
		t.Fatal("another campaign should not wait")
	} else {
		r()
	}
	short, cancel := context.WithTimeout(ctx, 20*time.Millisecond)
	defer cancel()
	if _, err := Acquire(short, "a"); err == nil {
		t.Fatal("a busy campaign should make the second caller wait")
	}
	release()
	if r, err := Acquire(ctx, "a"); err != nil {
		t.Fatal(err)
	} else {
		r()
	}
}
