package valueobject

type CompanyStatus string

const (
	CompanyStatusActive    CompanyStatus = "ACTIVE"
	CompanyStatusInactive  CompanyStatus = "INACTIVE"
	CompanyStatusSuspended CompanyStatus = "SUSPENDED"
)

var CompanyStatuss = []CompanyStatus{
	CompanyStatusActive,
	CompanyStatusInactive,
	CompanyStatusSuspended,
}

func (v CompanyStatus) Valid() bool {
	for _, value := range CompanyStatuss {
		if v == value {
			return true
		}
	}
	return false
}

func (v CompanyStatus) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}
