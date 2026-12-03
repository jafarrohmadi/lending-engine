package valueobject

type RepaymentStructure string

const (
	RepaymentStructureInstallment RepaymentStructure = "INSTALLMENT_BASED"
	RepaymentStructureStatement   RepaymentStructure = "STATEMENT_BASED"
	RepaymentStructureBullet      RepaymentStructure = "BULLET_REPAYMENT"
)

var RepaymentStructures = []RepaymentStructure{
	RepaymentStructureInstallment,
	RepaymentStructureStatement,
	RepaymentStructureBullet,
}

func (v RepaymentStructure) Valid() bool {
	for _, value := range RepaymentStructures {
		if v == value {
			return true
		}
	}
	return false
}

func (v RepaymentStructure) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}
