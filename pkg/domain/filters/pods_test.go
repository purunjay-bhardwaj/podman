//go:build !remote && (linux || freebsd)

package filters

import "testing"

// Regression test: GeneratePodFilterFunc("ctr-status", ...) validated
// filter values against a hand-maintained list
// (created/running/paused/stopped/exited/unknown) instead of the full set
// of container states in define.StringToContainerStatus. That list omitted
// "initialized" (define.ContainerStateCreated), "removing"
// (define.ContainerStateRemoving), and "stopping"
// (define.ContainerStateStopping), so `podman pod ps --filter
// ctr-status=<one of those>` was rejected outright with "<value> is not a
// valid status", even though those are real container states and the
// matching logic a few lines below already handles them correctly.
func TestGeneratePodFilterFuncCtrStatusAcceptsMissingRealStates(t *testing.T) {
	for _, status := range []string{"initialized", "removing", "stopping"} {
		fn, err := GeneratePodFilterFunc("ctr-status", []string{status}, nil)
		if err != nil {
			t.Errorf("ctr-status=%q: expected no error, got: %v", status, err)
		}
		if fn == nil {
			t.Errorf("ctr-status=%q: expected a non-nil filter func", status)
		}
	}
}

// Sanity check that genuinely invalid status values are still rejected, so
// the fix above does not silently accept arbitrary garbage.
func TestGeneratePodFilterFuncCtrStatusStillRejectsUnknownValues(t *testing.T) {
	_, err := GeneratePodFilterFunc("ctr-status", []string{"not-a-real-status"}, nil)
	if err == nil {
		t.Fatal("expected an error for an unknown status value, got nil")
	}
}

// Previously-accepted status values must keep working unmodified.
func TestGeneratePodFilterFuncCtrStatusAcceptsKnownValues(t *testing.T) {
	for _, status := range []string{"created", "running", "paused", "stopped", "exited", "unknown"} {
		if _, err := GeneratePodFilterFunc("ctr-status", []string{status}, nil); err != nil {
			t.Errorf("ctr-status=%q: expected no error, got: %v", status, err)
		}
	}
}
