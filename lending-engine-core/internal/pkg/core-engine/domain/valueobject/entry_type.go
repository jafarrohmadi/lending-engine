package valueobject

type EntryType string

const (
	EntryTypeDebit  EntryType = "DEBIT"
	EntryTypeCredit EntryType = "CREDIT"
)

var EntryTypes = []EntryType{
	EntryTypeDebit,
	EntryTypeCredit,
}

func (v EntryType) Valid() bool {
	for _, value := range EntryTypes {
		if v == value {
			return true
		}
	}
	return false
}

func (v EntryType) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}
