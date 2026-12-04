package worker

import (
	"testing"
	"time"
)

func TestBrokerRetryDelay_GrowsThenCaps(t *testing.T) {
	want := []time.Duration{
		30 * time.Second, time.Minute, 2 * time.Minute, 4 * time.Minute, 8 * time.Minute,
		16 * time.Minute, 32 * time.Minute, time.Hour, time.Hour, time.Hour,
	}
	for i, w := range want {
		if got := brokerRetryDelay(i + 1); got != w {
			t.Errorf("attempt %d: got %s, want %s", i+1, got, w)
		}
	}
	if brokerRetryDelay(0) != 30*time.Second || brokerRetryDelay(-3) != 30*time.Second {
		t.Error("a missing attempt count must behave like the first attempt")
	}
	if brokerRetryDelay(1000) != time.Hour {
		t.Error("a very large attempt count must stay at the cap")
	}
}
