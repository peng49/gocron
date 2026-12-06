package scheduler

import "testing"

func TestNextRunForSpec(t *testing.T) {
	if NextRunForSpec("* * * * *").IsZero() {
		t.Fatal("NextRunForSpec returned zero for a valid expression")
	}
	if !NextRunForSpec("not-a-cron").IsZero() {
		t.Fatal("NextRunForSpec returned a time for an invalid expression")
	}
}
