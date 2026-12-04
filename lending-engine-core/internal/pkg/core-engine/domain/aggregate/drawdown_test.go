package aggregate

import (
	"errors"
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
)

func cardAccount() *CreditAccount {
	return &CreditAccount{
		ID: "card-1", CompanyID: "co-1", State: valueobject.AccountStateActive, CurrencyCode: "IDR",
		RepaymentStructure: string(valueobject.RepaymentStructureStatement),
		CreditLimit:        "1000000.0000", EodBalancePrincipal: "0.0000", ReservedAmount: "0.0000", OriginalPrincipal: "0.0000",
	}
}

// F-05: a card cannot go past its limit, whether by authorizing or by settling.
func TestAuthorizeDrawdown_RejectsOverLimit(t *testing.T) {
	acc := cardAccount()
	if _, err := acc.AuthorizeDrawdown(n(900000)); err != nil {
		t.Fatal(err)
	}
	_, err := acc.AuthorizeDrawdown(n(200000))
	if !errors.Is(err, ErrInsufficientLimit) {
		t.Fatalf("expected ErrInsufficientLimit, got %v", err)
	}
	if acc.ReservedAmount != "900000.0000" {
		t.Fatalf("a refused authorization must not reserve anything, reserved=%s", acc.ReservedAmount)
	}
}

func TestAuthorizeDrawdown_OnlyForRevolvingAccounts(t *testing.T) {
	acc := cardAccount()
	acc.RepaymentStructure = string(valueobject.RepaymentStructureInstallment)
	if _, err := acc.AuthorizeDrawdown(n(1000)); !errors.Is(err, ErrDrawdownNotSupported) {
		t.Fatalf("expected ErrDrawdownNotSupported, got %v", err)
	}
}

func TestSettleDrawdown_RequiresAuthorizedDrawdownAndMatchesAmount(t *testing.T) {
	acc := cardAccount()
	d, err := acc.AuthorizeDrawdown(n(600000))
	if err != nil {
		t.Fatal(err)
	}

	// Amount above the authorization is refused and changes nothing.
	if _, err := acc.SettleDrawdown(d, n(700000)); !errors.Is(err, ErrDrawdownAmountExceeded) {
		t.Fatalf("expected ErrDrawdownAmountExceeded, got %v", err)
	}
	if acc.EodBalancePrincipal != "0.0000" || d.Status != valueobject.DrawdownStatusAuthorized {
		t.Fatalf("failed settlement changed state: balance=%s status=%s", acc.EodBalancePrincipal, d.Status)
	}

	// Settling for less releases the whole hold.
	txn, err := acc.SettleDrawdown(d, n(500000))
	if err != nil {
		t.Fatal(err)
	}
	if txn.Amount != "500000.0000" || txn.DrawdownID == nil || *txn.DrawdownID != d.ID {
		t.Fatalf("unexpected txn %+v", txn)
	}
	if acc.EodBalancePrincipal != "500000.0000" || acc.ReservedAmount != "0.0000" || acc.OriginalPrincipal != "500000.0000" {
		t.Fatalf("balance=%s reserved=%s original=%s", acc.EodBalancePrincipal, acc.ReservedAmount, acc.OriginalPrincipal)
	}
	if d.Status != valueobject.DrawdownStatusSettled || d.SettledAmount == nil || *d.SettledAmount != "500000.0000" || d.SettledAt == nil {
		t.Fatalf("drawdown not closed correctly: %+v", d)
	}

	// A second settlement of the same drawdown is refused.
	if _, err := acc.SettleDrawdown(d, n(500000)); !errors.Is(err, ErrDrawdownNotAuthorized) {
		t.Fatalf("expected ErrDrawdownNotAuthorized, got %v", err)
	}
	if acc.EodBalancePrincipal != "500000.0000" {
		t.Fatalf("second settlement changed the balance: %s", acc.EodBalancePrincipal)
	}
}

func TestSettleDrawdown_RejectsOtherAccountsDrawdown(t *testing.T) {
	a, b := cardAccount(), cardAccount()
	b.ID = "card-2"
	d, _ := a.AuthorizeDrawdown(n(1000))
	if _, err := b.SettleDrawdown(d, n(1000)); !errors.Is(err, ErrDrawdownNotFound) {
		t.Fatalf("expected ErrDrawdownNotFound for a foreign drawdown, got %v", err)
	}
}

func TestSettleDrawdown_RequiresActiveAccount(t *testing.T) {
	acc := cardAccount()
	d, _ := acc.AuthorizeDrawdown(n(1000))
	acc.State = valueobject.AccountStateFrozen
	if _, err := acc.SettleDrawdown(d, n(1000)); err == nil {
		t.Fatal("expected an error for a frozen account")
	}
}
