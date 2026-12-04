package valueobject

type TransactionType string

const (
	TransactionTypeDisbursement       TransactionType = "DISBURSEMENT"
	TransactionTypeRepaymentPrincipal TransactionType = "REPAYMENT_PRINCIPAL"
	TransactionTypeRepaymentInterest  TransactionType = "REPAYMENT_INTEREST"
	TransactionTypeRepaymentPenalty   TransactionType = "REPAYMENT_PENALTY"
	TransactionTypeRepaymentFee       TransactionType = "REPAYMENT_FEE"
	TransactionTypeInterestAccrual    TransactionType = "INTEREST_ACCRUAL"
	TransactionTypePenaltyAccrual     TransactionType = "PENALTY_ACCRUAL"
	TransactionTypeFeeCharge          TransactionType = "FEE_CHARGE"
	TransactionTypeOverpayment        TransactionType = "OVERPAYMENT"
	TransactionTypeReversal           TransactionType = "REVERSAL"
	TransactionTypeWriteOff           TransactionType = "WRITE_OFF"
	// Write-off of interest that the ledger recognised and was not paid (DR bad debt, CR interest receivable).
	TransactionTypeWriteOffInterest TransactionType = "WRITE_OFF_INTEREST"
	// Write-offs of penalty and fee. They are recognised on payment (cash basis), so nothing was
	// booked and these are not journaled; they record what the borrower no longer owes.
	TransactionTypeWriteOffPenalty TransactionType = "WRITE_OFF_PENALTY"
	TransactionTypeWriteOffFee     TransactionType = "WRITE_OFF_FEE"
)

var TransactionTypes = []TransactionType{
	TransactionTypeDisbursement,
	TransactionTypeRepaymentPrincipal,
	TransactionTypeRepaymentInterest,
	TransactionTypeRepaymentPenalty,
	TransactionTypeRepaymentFee,
	TransactionTypeInterestAccrual,
	TransactionTypePenaltyAccrual,
	TransactionTypeFeeCharge,
	TransactionTypeReversal,
	TransactionTypeWriteOff,
	TransactionTypeWriteOffInterest,
	TransactionTypeWriteOffPenalty,
	TransactionTypeWriteOffFee,
}

func (v TransactionType) Valid() bool {
	for _, value := range TransactionTypes {
		if v == value {
			return true
		}
	}
	return false
}

func (v TransactionType) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}
