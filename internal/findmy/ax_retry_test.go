package findmy

import (
	"errors"
	"testing"
	"time"
)

func TestSwitchTabWithRetryRetriesUntilControlExists(t *testing.T) {
	original := tabRetryInterval
	tabRetryInterval = time.Millisecond
	t.Cleanup(func() { tabRetryInterval = original })

	attempts := 0
	err := switchTabWithRetry("Devices", time.Second, func(string) error {
		attempts++
		if attempts < 3 {
			return errors.New("AXError -25212")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("expected retry to succeed, got %v", err)
	}
	if attempts != 3 {
		t.Fatalf("expected 3 attempts, got %d", attempts)
	}
}

func TestSwitchTabWithRetryReturnsLastErrorAfterTimeout(t *testing.T) {
	original := tabRetryInterval
	tabRetryInterval = 5 * time.Millisecond
	t.Cleanup(func() { tabRetryInterval = original })

	attempts := 0
	want := errors.New("AXError -25212")
	err := switchTabWithRetry("Devices", 20*time.Millisecond, func(string) error {
		attempts++
		return want
	})
	if !errors.Is(err, want) {
		t.Fatalf("expected last error %v, got %v", want, err)
	}
	if attempts < 2 {
		t.Fatalf("expected repeated attempts, got %d", attempts)
	}
}
