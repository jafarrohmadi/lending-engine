package valueobject

type RepaymentStructure string

const (
	RepaymentStructureInstallment RepaymentStructure = "INSTALLMENT_BASED"
	RepaymentStructureStatement   RepaymentStructure = "STATEMENT_BASED"
	RepaymentStructureBullet      RepaymentStructure = "BULLET_REPAYMENT"
)
