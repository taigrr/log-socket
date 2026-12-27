package log

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// A slow subscriber must retain the newest entries without delaying another
// subscriber or evicting entries from a differently filtered queue.
func TestClientQueueOverflowIsolation(t *testing.T) {
	const namespace = "queue-overflow"
	slow := CreateClient(namespace)
	fast := CreateClient(namespace)
	unrelated := CreateClient(namespace + "-other")
	for _, client := range []*Client{slow, fast, unrelated} {
		t.Cleanup(func() {
			if err := client.Destroy(); err != nil {
				t.Errorf("destroy client: %v", err)
			}
		})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	sentinel := Entry{Namespace: namespace + "-other", Output: "preserved", Level: "INFO"}
	Broadcast(sentinel)
	capacity := cap(slow.writer)
	// Refill after draining to verify overflow does not leave the queue unusable.
	for cycle := 0; cycle < 2; cycle++ {
		count := capacity*2 + 3
		for index := 0; index < count; index++ {
			want := Entry{Namespace: namespace, Output: fmt.Sprintf("%d/%d", cycle, index), Level: "INFO"}
			Broadcast(want)
			got, ok := fast.GetContext(ctx)
			if !ok || got.Output != want.Output || got.Namespace != namespace {
				t.Fatalf("fast subscriber: got %+v, %v; want %+v", got, ok, want)
			}
		}
		if got := len(slow.writer); got != capacity {
			t.Fatalf("queue size = %d; want %d", got, capacity)
		}
		for index := count - capacity; index < count; index++ {
			got, ok := slow.GetContext(ctx)
			want := fmt.Sprintf("%d/%d", cycle, index)
			if !ok || got.Output != want || got.Namespace != namespace {
				t.Fatalf("slow subscriber: got %+v, %v; want output %q", got, ok, want)
			}
		}
		if len(slow.writer) != 0 || len(fast.writer) != 0 {
			t.Fatal("drained subscribers contain duplicate entries")
		}
	}
	if got := len(unrelated.writer); got != 1 {
		t.Fatalf("unrelated queue size = %d; want 1", got)
	}
	got, ok := unrelated.GetContext(ctx)
	if !ok || got.Output != sentinel.Output || got.Namespace != sentinel.Namespace {
		t.Fatalf("unrelated entry was evicted: %+v, %v", got, ok)
	}
}
