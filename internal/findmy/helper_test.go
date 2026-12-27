package findmy

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSwitchTabReturnsHelperStderrInError(t *testing.T) {
	helperPath := filepath.Join(t.TempDir(), "fake-helper")
	script := "#!/bin/sh\necho 'could not select tab Devices: AXError -25212' >&2\nexit 1\n"
	if err := os.WriteFile(helperPath, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FINDMY_HELPER", helperPath)

	err := SwitchTab("Devices")
	if err == nil || err.Error() != "could not select tab Devices: AXError -25212" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSwitchTabSucceedsWhenHelperSucceeds(t *testing.T) {
	helperPath := filepath.Join(t.TempDir(), "fake-helper")
	if err := os.WriteFile(helperPath, []byte("#!/bin/sh\necho '{}'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FINDMY_HELPER", helperPath)

	if err := SwitchTab("Devices"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
