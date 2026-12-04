package integration

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/event"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/crediq/core/pkg/util/decimal"
)

// IntegrationEventMapper maps a specific type of DomainEvent.
type IntegrationEventMapper interface {
	Supports(domainEvent event.DomainEvent) bool
	Map(domainEvent event.DomainEvent) (*repository.OutboxEvent, error)
}

// OutboxMapper manages the mapping of domain events to outbox events.
type OutboxMapper struct {
	mappers []IntegrationEventMapper
}

// NewOutboxMapper creates a new OutboxMapper registry.
func NewOutboxMapper(mappers ...IntegrationEventMapper) *OutboxMapper {
	return &OutboxMapper{mappers: mappers}
}

// MapEvent maps a DomainEvent to a repository.OutboxEvent.
func (m *OutboxMapper) MapEvent(domainEvent event.DomainEvent) (*repository.OutboxEvent, error) {
	for _, mapper := range m.mappers {
		if mapper.Supports(domainEvent) {
			return mapper.Map(domainEvent)
		}
	}
	return nil, fmt.Errorf("no outbox event mapper found for domain event type %T", domainEvent)
}

// DefaultMappers returns a slice of all default outbox event mappers.
func DefaultMappers() []IntegrationEventMapper {
	return []IntegrationEventMapper{
		&LoanDisbursedMapper{},
		&PaymentReceivedMapper{},
		&PaymentReversedMapper{},
		&AccountInArrearsMapper{},
		&AccountDefaultedMapper{},
		&AccountWrittenOffMapper{},
		&AccountRestructuredMapper{},
		&AccountClosedMapper{},
		&DrawdownSettledMapper{},
		&DrawdownAuthorizedMapper{},
		&StatementIssuedMapper{},
	}
}

// --- Concrete Mapper Implementations ---

// LoanDisbursedMapper maps event.LoanDisbursed
type LoanDisbursedMapper struct{}

func (m *LoanDisbursedMapper) Supports(e event.DomainEvent) bool {
	_, ok := e.(*event.LoanDisbursed)
	return ok
}

func (m *LoanDisbursedMapper) Map(de event.DomainEvent) (*repository.OutboxEvent, error) {
	e, ok := de.(*event.LoanDisbursed)
	if !ok {
		return nil, fmt.Errorf("invalid event type: expected *event.LoanDisbursed, got %T", de)
	}

	payloadStruct := struct {
		AccountID          string `json:"account_id"`
		CompanyID          string `json:"company_id"`
		CreditProductID    string `json:"credit_product_id"`
		UserID             string `json:"user_id"`
		State              string `json:"state"`
		CreditLimit        string `json:"credit_limit"`
		Currency           string `json:"currency"`
		RepaymentStructure string `json:"repayment_structure"`
		ActivatedAt        string `json:"activated_at"`
	}{
		AccountID:          e.AccountID,
		CompanyID:          e.CompanyID,
		CreditProductID:    e.CreditProductID,
		UserID:             e.UserID,
		State:              e.State,
		CreditLimit:        e.CreditLimit,
		Currency:           e.Currency,
		RepaymentStructure: e.RepaymentStructure,
		ActivatedAt:        e.DisbursedAt.UTC().Format(time.RFC3339),
	}

	payloadBytes, err := json.Marshal(payloadStruct)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal LoanDisbursed payload: %w", err)
	}

	return repository.BuildOutboxEvent(
		e.CompanyID,
		repository.OutboxAggregateAccount,
		e.AccountID,
		repository.OutboxEventAccountActivated,
		string(payloadBytes),
	), nil
}

// PaymentReceivedMapper maps event.PaymentReceived
type PaymentReceivedMapper struct{}

func (m *PaymentReceivedMapper) Supports(e event.DomainEvent) bool {
	_, ok := e.(*event.PaymentReceived)
	return ok
}

func (m *PaymentReceivedMapper) Map(de event.DomainEvent) (*repository.OutboxEvent, error) {
	e, ok := de.(*event.PaymentReceived)
	if !ok {
		return nil, fmt.Errorf("invalid event type: expected *event.PaymentReceived, got %T", de)
	}

	payloadStruct := struct {
		AccountID         string `json:"account_id"`
		CompanyID         string `json:"company_id"`
		PaymentID         string `json:"payment_id"`
		Amount            string `json:"amount"`
		Currency          string `json:"currency"`
		PaymentMethod     string `json:"payment_method"`
		ExternalReference string `json:"external_reference"`
		PrincipalApplied  string `json:"principal_applied"`
		InterestApplied   string `json:"interest_applied"`
		PenaltyApplied    string `json:"penalty_applied"`
		FeeApplied        string `json:"fee_applied"`
		ProcessedAt       string `json:"processed_at"`
		AccountStateAfter string `json:"account_state_after"`
	}{
		AccountID:         e.AccountID,
		CompanyID:         e.CompanyID,
		PaymentID:         e.PaymentID,
		Amount:            e.Amount,
		Currency:          e.Currency,
		PaymentMethod:     e.PaymentMethod,
		ExternalReference: e.ExternalReference,
		PrincipalApplied:  e.PrincipalApplied,
		InterestApplied:   e.InterestApplied,
		PenaltyApplied:    e.PenaltyApplied,
		FeeApplied:        e.FeeApplied,
		ProcessedAt:       e.PaymentDate.UTC().Format("2006-01-02T15:04:05Z"),
		AccountStateAfter: e.AccountStateAfter,
	}

	payloadBytes, err := json.Marshal(payloadStruct)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal PaymentReceived payload: %w", err)
	}

	return repository.BuildOutboxEvent(
		e.CompanyID,
		repository.OutboxAggregatePayment,
		e.PaymentID,
		repository.OutboxEventPaymentCompleted,
		string(payloadBytes),
	), nil
}

// PaymentReversedMapper maps event.PaymentReversed
type PaymentReversedMapper struct{}

func (m *PaymentReversedMapper) Supports(e event.DomainEvent) bool {
	_, ok := e.(*event.PaymentReversed)
	return ok
}

func (m *PaymentReversedMapper) Map(de event.DomainEvent) (*repository.OutboxEvent, error) {
	e, ok := de.(*event.PaymentReversed)
	if !ok {
		return nil, fmt.Errorf("invalid event type: expected *event.PaymentReversed, got %T", de)
	}

	payloadStruct := struct {
		AccountID         string `json:"account_id"`
		CompanyID         string `json:"company_id"`
		OriginalPaymentID string `json:"original_payment_id"`
		ReversalPaymentID string `json:"reversal_payment_id"`
		ReversalReference string `json:"reversal_reference"`
		AmountReversed    string `json:"amount_reversed"`
		Currency          string `json:"currency"`
		ReversalReason    string `json:"reversal_reason"`
		PrincipalReversed string `json:"principal_reversed"`
		InterestReversed  string `json:"interest_reversed"`
		PenaltyReversed   string `json:"penalty_reversed"`
		ReversedAt        string `json:"reversed_at"`
	}{
		AccountID:         e.AccountID,
		CompanyID:         e.CompanyID,
		OriginalPaymentID: e.PaymentID,
		ReversalPaymentID: e.ReversalPaymentID,
		ReversalReference: e.ReversalReference,
		AmountReversed:    e.AmountReversed,
		Currency:          e.Currency,
		ReversalReason:    e.ReversalReason,
		PrincipalReversed: e.PrincipalReversed,
		InterestReversed:  e.InterestReversed,
		PenaltyReversed:   e.PenaltyReversed,
		ReversedAt:        e.ReversedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}

	payloadBytes, err := json.Marshal(payloadStruct)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal PaymentReversed payload: %w", err)
	}

	return repository.BuildOutboxEvent(
		e.CompanyID,
		repository.OutboxAggregatePayment,
		e.PaymentID,
		repository.OutboxEventPaymentReversed,
		string(payloadBytes),
	), nil
}

// AccountInArrearsMapper maps event.AccountInArrears
type AccountInArrearsMapper struct{}

func (m *AccountInArrearsMapper) Supports(e event.DomainEvent) bool {
	_, ok := e.(*event.AccountInArrears)
	return ok
}

func (m *AccountInArrearsMapper) Map(de event.DomainEvent) (*repository.OutboxEvent, error) {
	e, ok := de.(*event.AccountInArrears)
	if !ok {
		return nil, fmt.Errorf("invalid event type: expected *event.AccountInArrears, got %T", de)
	}

	payloadStruct := struct {
		AccountID          string `json:"account_id"`
		CompanyID          string `json:"company_id"`
		State              string `json:"state"`
		DaysPastDue        int    `json:"days_past_due"`
		FirstOverdueDate   string `json:"first_overdue_date"`
		TotalOverdueAmount string `json:"total_overdue_amount"`
		OccurredAt         string `json:"occurred_at"`
	}{
		AccountID:          e.AccountID,
		CompanyID:          e.CompanyID,
		State:              "IN_ARREARS",
		DaysPastDue:        e.DaysPastDue,
		FirstOverdueDate:   e.DueDate.Format("2006-01-02"),
		TotalOverdueAmount: e.OutstandingBalance,
		OccurredAt:         e.OccurredAt().UTC().Format(time.RFC3339),
	}

	payloadBytes, err := json.Marshal(payloadStruct)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal AccountInArrears payload: %w", err)
	}

	return repository.BuildOutboxEvent(
		e.CompanyID,
		repository.OutboxAggregateAccount,
		e.AccountID,
		repository.OutboxEventAccountInArrears,
		string(payloadBytes),
	), nil
}

// AccountDefaultedMapper maps event.AccountDefaulted
type AccountDefaultedMapper struct{}

func (m *AccountDefaultedMapper) Supports(e event.DomainEvent) bool {
	_, ok := e.(*event.AccountDefaulted)
	return ok
}

func (m *AccountDefaultedMapper) Map(de event.DomainEvent) (*repository.OutboxEvent, error) {
	e, ok := de.(*event.AccountDefaulted)
	if !ok {
		return nil, fmt.Errorf("invalid event type: expected *event.AccountDefaulted, got %T", de)
	}

	payloadStruct := struct {
		AccountID            string `json:"account_id"`
		CompanyID            string `json:"company_id"`
		State                string `json:"state"`
		DaysPastDue          int    `json:"days_past_due"`
		DefaultDPDThreshold  int    `json:"default_dpd_threshold"`
		OutstandingPrincipal string `json:"outstanding_principal"`
		OutstandingInterest  string `json:"outstanding_interest"`
		OutstandingPenalty   string `json:"outstanding_penalty"`
		DefaultedAt          string `json:"defaulted_at"`
	}{
		AccountID:            e.AccountID,
		CompanyID:            e.CompanyID,
		State:                "DEFAULT",
		DaysPastDue:          e.DaysPastDue,
		DefaultDPDThreshold:  e.DefaultDPDThreshold,
		OutstandingPrincipal: e.OutstandingPrincipal,
		OutstandingInterest:  e.OutstandingInterest,
		OutstandingPenalty:   e.OutstandingPenalty,
		DefaultedAt:          e.DefaultedAt.UTC().Format(time.RFC3339),
	}

	payloadBytes, err := json.Marshal(payloadStruct)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal AccountDefaulted payload: %w", err)
	}

	return repository.BuildOutboxEvent(
		e.CompanyID,
		repository.OutboxAggregateAccount,
		e.AccountID,
		repository.OutboxEventAccountDefault,
		string(payloadBytes),
	), nil
}

// AccountWrittenOffMapper maps event.AccountWrittenOff
type AccountWrittenOffMapper struct{}

func (m *AccountWrittenOffMapper) Supports(e event.DomainEvent) bool {
	_, ok := e.(*event.AccountWrittenOff)
	return ok
}

func (m *AccountWrittenOffMapper) Map(de event.DomainEvent) (*repository.OutboxEvent, error) {
	e, ok := de.(*event.AccountWrittenOff)
	if !ok {
		return nil, fmt.Errorf("invalid event type: expected *event.AccountWrittenOff, got %T", de)
	}

	payloadStruct := struct {
		AccountID           string `json:"account_id"`
		CompanyID           string `json:"company_id"`
		State               string `json:"state"`
		DaysPastDue         int    `json:"days_past_due"`
		PrincipalWrittenOff string `json:"principal_written_off"`
		InterestWrittenOff  string `json:"interest_written_off"`
		PenaltyWrittenOff   string `json:"penalty_written_off"`
		FeeWrittenOff       string `json:"fee_written_off"`
		WrittenOffAt        string `json:"written_off_at"`
	}{
		AccountID:           e.AccountID,
		CompanyID:           e.CompanyID,
		State:               "WRITE_OFF",
		DaysPastDue:         e.DaysPastDue,
		PrincipalWrittenOff: e.PrincipalWrittenOff,
		InterestWrittenOff:  e.InterestWrittenOff,
		PenaltyWrittenOff:   e.PenaltyWrittenOff,
		FeeWrittenOff:       e.FeeWrittenOff,
		WrittenOffAt:        e.WrittenOffAt.UTC().Format(time.RFC3339),
	}

	payloadBytes, err := json.Marshal(payloadStruct)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal AccountWrittenOff payload: %w", err)
	}

	return repository.BuildOutboxEvent(
		e.CompanyID,
		repository.OutboxAggregateAccount,
		e.AccountID,
		repository.OutboxEventAccountWrittenOff,
		string(payloadBytes),
	), nil
}

// AccountRestructuredMapper maps event.AccountRestructured
type AccountRestructuredMapper struct{}

func (m *AccountRestructuredMapper) Supports(e event.DomainEvent) bool {
	_, ok := e.(*event.AccountRestructured)
	return ok
}

func (m *AccountRestructuredMapper) Map(de event.DomainEvent) (*repository.OutboxEvent, error) {
	e, ok := de.(*event.AccountRestructured)
	if !ok {
		return nil, fmt.Errorf("invalid event type: expected *event.AccountRestructured, got %T", de)
	}

	payloadStruct := struct {
		AccountID              string `json:"account_id"`
		CompanyID              string `json:"company_id"`
		OldTenor               int    `json:"old_tenor"`
		NewTenor               int    `json:"new_tenor"`
		OldRate                string `json:"old_rate"`
		NewRate                string `json:"new_rate"`
		ReamortizationStrategy string `json:"reamortization_strategy"`
		OldSchedulesCount      int    `json:"old_schedules_count"`
		NewSchedulesCount      int    `json:"new_schedules_count"`
		RestructuredAt         string `json:"restructured_at"`
	}{
		AccountID:              e.AccountID,
		CompanyID:              e.CompanyID,
		OldTenor:               e.OldTenor,
		NewTenor:               e.NewTenor,
		OldRate:                e.OldRate,
		NewRate:                e.NewRate,
		ReamortizationStrategy: e.ReamortizationStrategy,
		OldSchedulesCount:      e.OldSchedulesCount,
		NewSchedulesCount:      e.NewSchedulesCount,
		RestructuredAt:         e.RestructuredAt.UTC().Format(time.RFC3339),
	}

	payloadBytes, err := json.Marshal(payloadStruct)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal AccountRestructured payload: %w", err)
	}

	return repository.BuildOutboxEvent(
		e.CompanyID,
		repository.OutboxAggregateAccount,
		e.AccountID,
		repository.OutboxEventAccountRestructured,
		string(payloadBytes),
	), nil
}

// AccountClosedMapper maps event.AccountClosed
type AccountClosedMapper struct{}

func (m *AccountClosedMapper) Supports(e event.DomainEvent) bool {
	_, ok := e.(*event.AccountClosed)
	return ok
}

func (m *AccountClosedMapper) Map(de event.DomainEvent) (*repository.OutboxEvent, error) {
	e, ok := de.(*event.AccountClosed)
	if !ok {
		return nil, fmt.Errorf("invalid event type: expected *event.AccountClosed, got %T", de)
	}

	payloadStruct := struct {
		AccountID            string `json:"account_id"`
		CompanyID            string `json:"company_id"`
		State                string `json:"state"`
		ClosureReason        string `json:"closure_reason"`
		ClosedAt             string `json:"closed_at"`
		TotalPrincipalRepaid string `json:"total_principal_repaid"`
		TotalInterestPaid    string `json:"total_interest_paid"`
		TotalPenaltyPaid     string `json:"total_penalty_paid"`
		TotalFeesPaid        string `json:"total_fees_paid"`
	}{
		AccountID:            e.AccountID,
		CompanyID:            e.CompanyID,
		State:                "CLOSED",
		ClosureReason:        e.Reason,
		ClosedAt:             e.ClosedAt.UTC().Format(time.RFC3339),
		TotalPrincipalRepaid: e.TotalPrincipalRepaid,
		TotalInterestPaid:    e.TotalInterestPaid,
		TotalPenaltyPaid:     e.TotalPenaltyPaid,
		TotalFeesPaid:        e.TotalFeesPaid,
	}

	payloadBytes, err := json.Marshal(payloadStruct)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal AccountClosed payload: %w", err)
	}

	return repository.BuildOutboxEvent(
		e.CompanyID,
		repository.OutboxAggregateAccount,
		e.AccountID,
		repository.OutboxEventAccountClosed,
		string(payloadBytes),
	), nil
}

// DrawdownSettledMapper maps event.DrawdownSettled
type DrawdownSettledMapper struct{}

func (m *DrawdownSettledMapper) Supports(e event.DomainEvent) bool {
	_, ok := e.(*event.DrawdownSettled)
	return ok
}

func (m *DrawdownSettledMapper) Map(de event.DomainEvent) (*repository.OutboxEvent, error) {
	e, ok := de.(*event.DrawdownSettled)
	if !ok {
		return nil, fmt.Errorf("invalid event type: expected *event.DrawdownSettled, got %T", de)
	}

	payloadStruct := struct {
		DrawdownID    string      `json:"drawdown_id"`
		TransactionID string      `json:"transaction_id"`
		AccountID     string      `json:"account_id"`
		Amount        json.Number `json:"amount"`
		Status        string      `json:"status"`
	}{
		DrawdownID:    e.DrawdownID,
		TransactionID: e.TransactionID,
		AccountID:     e.AccountID,
		Amount:        json.Number(e.Amount.String()), // shortest form, as the float encoding gave
		Status:        "SETTLED",
	}

	payloadBytes, err := json.Marshal(payloadStruct)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal DrawdownSettled payload: %w", err)
	}

	return repository.BuildOutboxEvent(
		e.CompanyID,
		repository.OutboxAggregateAccount,
		e.AccountID,
		repository.OutboxEventDrawdownSettled,
		string(payloadBytes),
	), nil
}

// DrawdownAuthorizedMapper maps event.DrawdownAuthorized. The payload keeps the shape the usecase
// used to format by hand, including the amount as a number with two decimals.
type DrawdownAuthorizedMapper struct{}

func (m *DrawdownAuthorizedMapper) Supports(e event.DomainEvent) bool {
	_, ok := e.(*event.DrawdownAuthorized)
	return ok
}

func (m *DrawdownAuthorizedMapper) Map(de event.DomainEvent) (*repository.OutboxEvent, error) {
	e, ok := de.(*event.DrawdownAuthorized)
	if !ok {
		return nil, fmt.Errorf("invalid event type: expected *event.DrawdownAuthorized, got %T", de)
	}

	payloadStruct := struct {
		DrawdownID string      `json:"drawdown_id"`
		AccountID  string      `json:"account_id"`
		Amount     json.Number `json:"amount"`
		Status     string      `json:"status"`
	}{
		DrawdownID: e.DrawdownID,
		AccountID:  e.AccountID,
		Amount:     json.Number(decimal.FormatScale(e.Amount, 2)),
		Status:     "AUTHORIZED",
	}

	payloadBytes, err := json.Marshal(payloadStruct)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal DrawdownAuthorized payload: %w", err)
	}

	return repository.BuildOutboxEvent(
		e.CompanyID,
		repository.OutboxAggregateAccount,
		e.AccountID,
		repository.OutboxEventDrawdownAuthorized,
		string(payloadBytes),
	), nil
}

// StatementIssuedMapper maps event.StatementIssued. Dates keep their own zone, as before.
type StatementIssuedMapper struct{}

func (m *StatementIssuedMapper) Supports(e event.DomainEvent) bool {
	_, ok := e.(*event.StatementIssued)
	return ok
}

func (m *StatementIssuedMapper) Map(de event.DomainEvent) (*repository.OutboxEvent, error) {
	e, ok := de.(*event.StatementIssued)
	if !ok {
		return nil, fmt.Errorf("invalid event type: expected *event.StatementIssued, got %T", de)
	}

	payloadStruct := struct {
		StatementID   string `json:"statement_id"`
		AccountID     string `json:"account_id"`
		StatementDate string `json:"statement_date"`
		DueDate       string `json:"due_date"`
	}{
		StatementID:   e.StatementID,
		AccountID:     e.AccountID,
		StatementDate: e.StatementDate.Format(time.RFC3339),
		DueDate:       e.DueDate.Format(time.RFC3339),
	}

	payloadBytes, err := json.Marshal(payloadStruct)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal StatementIssued payload: %w", err)
	}

	return repository.BuildOutboxEvent(
		e.CompanyID,
		repository.OutboxAggregateAccount,
		e.AccountID,
		repository.OutboxEventStatementIssued,
		string(payloadBytes),
	), nil
}
