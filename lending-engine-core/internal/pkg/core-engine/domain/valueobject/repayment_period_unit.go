package valueobject

type RepaymentPeriodUnit string

const (
	PeriodDay    RepaymentPeriodUnit = "DAY"
	PeriodDays   RepaymentPeriodUnit = "DAYS"
	PeriodWeek   RepaymentPeriodUnit = "WEEK"
	PeriodWeeks  RepaymentPeriodUnit = "WEEKS"
	PeriodMonth  RepaymentPeriodUnit = "MONTH"
	PeriodMonths RepaymentPeriodUnit = "MONTHS"
	PeriodYear   RepaymentPeriodUnit = "YEAR"
	PeriodYears  RepaymentPeriodUnit = "YEARS"
)

var RepaymentPeriodUnits = []RepaymentPeriodUnit{
	PeriodDay,
	PeriodDays,
	PeriodWeek,
	PeriodWeeks,
	PeriodMonth,
	PeriodMonths,
	PeriodYear,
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
