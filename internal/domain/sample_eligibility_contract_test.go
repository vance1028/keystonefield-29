package domain

import (
	"testing"
	"time"
)

func TestTestingEligibilityRequiresCurrentReceivedSample(t *testing.T) {
	now := time.Date(2026, 8, 18, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name      string
		status    SampleStatus
		expiresAt time.Time
	}{
		{name: "not received", status: SamplePlanned, expiresAt: now.Add(time.Hour)},
		{name: "expired", status: SampleReceived, expiresAt: now.Add(-time.Minute)},
	}
	for _, test := range tests {
		if EligibleForTesting(test.status, test.expiresAt, now) {
			t.Fatalf("%s sample is eligible", test.name)
		}
	}
}
