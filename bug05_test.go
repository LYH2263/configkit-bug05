package configkit_test

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/LYH2263/go-configkit/internal/watch"
)

func TestBug05_WatchTriggerAllHandlers(t *testing.T) {
	w := watch.New()
	var count atomic.Int32
	path := "/cfg/app.json"
	_ = w.Watch(context.Background(), path, func(ev watch.Event) { count.Add(1) })
	_ = w.Watch(context.Background(), path, func(ev watch.Event) { count.Add(1) })
	w.Trigger(path, "hot_reload")
	if count.Load() != 2 {
		t.Fatalf("want 2 handler invocations, got %d", count.Load())
	}
}
