package server

import (
	"os"
	"testing"
)

func TestOldSettingsStillWork(t *testing.T) {
	t.Setenv("FAMILYTV_RENAME_CHECK", "old")
	t.Setenv("FAMILYTV_RENAME_KEEP", "old")
	t.Setenv("MONTESSORI_RENAME_KEEP", "new")
	os.Unsetenv("MONTESSORI_RENAME_CHECK")
	t.Cleanup(func() { os.Unsetenv("MONTESSORI_RENAME_CHECK") })
	AdoptOldSettings()
	if got := os.Getenv("MONTESSORI_RENAME_CHECK"); got != "old" {
		t.Fatalf("old setting not carried over: %q", got)
	}
	if got := os.Getenv("MONTESSORI_RENAME_KEEP"); got != "new" {
		t.Fatalf("new setting was overwritten: %q", got)
	}
}
