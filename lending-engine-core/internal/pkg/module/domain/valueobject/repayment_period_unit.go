package valueobject

type RepaymentPeriodUnit string

const (
	PeriodDays   RepaymentPeriodUnit = "DAYS"
	PeriodWeeks  RepaymentPeriodUnit = "WEEKS"
	PeriodMonths RepaymentPeriodUnit = "MONTHS"
	PeriodYears  RepaymentPeriodUnit = "YEARS"
)

var RepaymentPeriodUnits = []RepaymentPeriodUnit{
	PeriodDays,
	PeriodWeeks,
	PeriodMonths,
	PeriodYears,
}

func (v RepaymentPeriodUnit) Valid() bool {
	for _, value := range RepaymentPeriodUnits {
		if v == value {
			return true
		}
	}
	return false
}

func (v RepaymentPeriodUnit) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}
