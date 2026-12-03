package valueobject

type ReamortizationStrategy string

const (
	ReamortizationStrategyLastInstallment ReamortizationStrategy = "LAST_INSTALLMENT"
	ReamortizationStrategyProRata         ReamortizationStrategy = "PRO_RATA"
)
