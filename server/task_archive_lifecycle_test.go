package server

import (
	"context"
	"testing"
	"time"
)

// Exercise the public constructor and Close path with a live parent context.
// This regression requires the disposable PostgreSQL fixture used by server tests.
func TestServerCloseStopsArchiveWorkerWithoutParentCancellation(t *testing.T) {
	m, err := NewManager(t.TempDir(), "")
	if err != nil {
		t.Fatalf("isolated PostgreSQL fixture required: %v", err)
	}
	t.Cleanup(func() {
		if err := m.Close(); err != nil {
			t.Errorf("close manager: %v", err)
		}
	})

	parent, cancelParent := context.WithCancel(context.Background())
	t.Cleanup(cancelParent)
	s := New(parent, m, t.TempDir(), t.TempDir(), t.TempDir())

	archiveStopped := make(chan struct{})
	go func() {
		s.archiveWG.Wait()
		close(archiveStopped)
	}()
	closed := make(chan struct{})
	// On the unfixed base, Close waits forever for the uncancelled parent.
	// Cancel only during cleanup so the expected RED does not leak the fixture.
	t.Cleanup(func() {
		cancelParent()
		select {
		case <-closed:
		case <-time.After(5 * time.Second):
			t.Error("server Close did not finish during cleanup")
		}
		select {
		case <-archiveStopped:
		case <-time.After(5 * time.Second):
			t.Error("archive worker did not finish during cleanup")
		}
	})

	go func() {
		s.Close()
		close(closed)
	}()
	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Fatal("Close must stop the server without cancelling its parent")
	}
	if parent.Err() != nil {
		t.Fatalf("closing a server cancelled its owner: %v", parent.Err())
	}
	if s.ctx.Err() != context.Canceled {
		t.Fatalf("server context after Close: %v, want context.Canceled", s.ctx.Err())
	}
	select {
	case <-archiveStopped:
	case <-time.After(5 * time.Second):
		t.Fatal("archive worker survived Close")
	}
}
