package updater

import (
	"testing"
	"time"
)

func TestScaledBodyTimeoutAllowsLargeDownloads(t *testing.T) {
	base := 30 * time.Second
	got := scaledBodyTimeout(base, 512*minimumBodyRate)
	want := base + 512*time.Second
	if got != want {
		t.Fatalf("scaled body timeout = %s, want %s", got, want)
	}
}

func TestScaledBodyTimeoutUsesBaseForUnknownLength(t *testing.T) {
	base := 30 * time.Second
	if got := scaledBodyTimeout(base, -1); got != base {
		t.Fatalf("unknown-length body timeout = %s, want %s", got, base)
	}
}
