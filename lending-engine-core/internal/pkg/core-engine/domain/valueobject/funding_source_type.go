package valueobject

type FundingSourceType string

const (
	FundingSourceTypeBank          FundingSourceType = "BANK"
	FundingSourceTypeInstitutional FundingSourceType = "INSTITUTIONAL"
	FundingSourceTypePeerToPeer    FundingSourceType = "PEER_TO_PEER"
)

var FundingSourceTypes = []FundingSourceType{
	FundingSourceTypeBank,
	FundingSourceTypeInstitutional,
	FundingSourceTypePeerToPeer,
}

func (v FundingSourceType) Valid() bool {
	for _, value := range FundingSourceTypes {
		if v == value {
			return true
		}
	}
	return false
}

func (v FundingSourceType) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}
