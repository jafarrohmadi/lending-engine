package usecase

import (
	"testing"
	"time"
)

// The webhook sender used 2^retry_count minutes with no cap. After about 27 failures the
// time.Duration overflowed and the next retry could land in the past, so a dead endpoint was
// called on every run forever.
func TestWebhookRetryDelay_GrowsThenCaps(t *testing.T) {
	cases := map[int]time.Duration{
		0:   time.Minute,
		1:   time.Minute,
		2:   2 * time.Minute,
		3:   4 * time.Minute,
		6:   32 * time.Minute,
		7:   time.Hour,
		30:  time.Hour,
		100: time.Hour,
	}
	for retries, want := range cases {
		if got := webhookRetryDelay(retries); got != want {
			t.Errorf("webhookRetryDelay(%d) = %v, want %v", retries, got, want)
		}
	}
}
