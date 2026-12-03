package valueobject

type DaysInYear string

const (
	DaysInYear360    DaysInYear = "360"
	DaysInYear365    DaysInYear = "365"
	DaysInYearActual DaysInYear = "ACTUAL"
)

var DaysInYearValues = []DaysInYear{
	DaysInYear360,
	DaysInYear365,
	DaysInYearActual,
}

func (v DaysInYear) Valid() bool {
	for _, value := range DaysInYearValues {
		if v == value {
			return true
		}
	}
	return false
}

func (v DaysInYear) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}
