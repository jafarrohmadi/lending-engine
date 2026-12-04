package consumer

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/crediq/core/pkg/contextdecorator"
)

type fakeDelivery struct{ acked, nacked int }

func (d *fakeDelivery) Ack(bool) error        { d.acked++; return nil }
func (d *fakeDelivery) Nack(bool, bool) error { d.nacked++; return nil }

type fakeEOD struct {
	calls   int
	err     error
	company string
	account string
	date    time.Time
}

func (f *fakeEOD) Execute(context.Context, time.Time) error { return nil }
func (f *fakeEOD) ExecuteForAccount(ctx context.Context, accountID string, now time.Time) error {
	f.calls++
	f.company = contextdecorator.NewContextDecorator().GetCompanyIDCtx(ctx)
	f.account, f.date = accountID, now
	return f.err
}

type deadLetters struct {
	reasons []string
	err     error
}

func (d *deadLetters) publish(_ context.Context, _ []byte, reason string) error {
	if d.err != nil {
		return d.err
	}
	d.reasons = append(d.reasons, reason)
	return nil
}

const good = `{"company_id":"co-1","account_id":"acc-1","eod_date":"2027-01-14T00:00:00Z"}`

// ledger-and-eod 5.4: a message that is not processed goes to the DLQ with the reason in a header,
// and is never acknowledged without either succeeding or being dead-lettered.
func TestHandleEODMessage(t *testing.T) {
	cases := []struct {
		name       string
		body       string
		eodErr     error
		wantCalls  int
		wantReason string // empty: processed and acked without a dead letter
	}{
		{"processed", good, nil, 1, ""},
		{"malformed JSON goes to the DLQ without running EOD", `{not json`, nil, 0, "invalid message"},
		{"missing company", `{"account_id":"acc-1","eod_date":"2027-01-14T00:00:00Z"}`, nil, 0, "company_id"},
		{"missing account", `{"company_id":"co-1","eod_date":"2027-01-14T00:00:00Z"}`, nil, 0, "account_id"},
		{"missing date (would run EOD for year 1)", `{"company_id":"co-1","account_id":"acc-1"}`, nil, 0, "eod_date"},
		{"EOD failure goes to the DLQ with the error", good, errors.New("account acc-1 not found"), 1, "account acc-1 not found"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, eod, dl := &fakeDelivery{}, &fakeEOD{err: tc.eodErr}, &deadLetters{}
			HandleEODMessage(context.Background(), []byte(tc.body), d, eod, dl.publish, nil)
			if eod.calls != tc.wantCalls {
				t.Fatalf("EOD ran %d times, want %d", eod.calls, tc.wantCalls)
			}
			if d.acked != 1 || d.nacked != 0 {
				t.Fatalf("acked %d nacked %d, want acked once", d.acked, d.nacked)
			}
			if tc.wantReason == "" {
				if len(dl.reasons) != 0 {
					t.Fatalf("unexpected dead letter %v", dl.reasons)
				}
				if eod.company != "co-1" || eod.account != "acc-1" || !eod.date.Equal(time.Date(2027, 1, 14, 0, 0, 0, 0, time.UTC)) {
					t.Fatalf("EOD got company %q account %q date %v", eod.company, eod.account, eod.date)
				}
				return
			}
			if len(dl.reasons) != 1 || !strings.Contains(dl.reasons[0], tc.wantReason) {
				t.Fatalf("dead-letter reasons %v, want one containing %q", dl.reasons, tc.wantReason)
			}
		})
	}
}

// If the dead letter cannot be published, the message is nacked without requeue, so the queue's
// own dead-letter policy still keeps it (without the reason header). It is never acked.
func TestHandleEODMessage_DeadLetterPublishFails(t *testing.T) {
	d, eod, dl := &fakeDelivery{}, &fakeEOD{err: errors.New("db down")}, &deadLetters{err: errors.New("channel closed")}
	HandleEODMessage(context.Background(), []byte(good), d, eod, dl.publish, nil)
	if d.acked != 0 || d.nacked != 1 {
		t.Fatalf("acked %d nacked %d, want nacked once", d.acked, d.nacked)
	}
}
