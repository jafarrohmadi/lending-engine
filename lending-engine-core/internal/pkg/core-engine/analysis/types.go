package analysis

type RateScheduleItem struct {
	Rate           string `json:"rate"`
	DurationMonths *int   `json:"duration_months"` // nil for last tier
}

// SoftFactors holds the 4 new optional lifecycle factors.
// These NEVER affect PMT/DBR — they only influence confidence, assumptions,
// household_shock_scenario, and advisory_notes (all FULL-depth only).
type SoftFactors struct {
	Dependents           *int     // 0-4; 4 = "4 or more"
	LifeChanges          []string // enum: PLANNING_CHILDREN | CAREER_CHANGE | FLOATING_RATE_INCREASE | HIGH_INFLATION
	LocationPreference   string   // enum: JAKARTA | SURABAYA | BANDUNG | OTHER
	MoveInTimeline       string   // enum: LESS_THAN_6_MONTHS | 6_12_MONTHS | MORE_THAN_12_MONTHS
}

// LifeChange enum values
const (
	LifeChangePlanningChildren   = "PLANNING_CHILDREN"
	LifeChangeCareerChange       = "CAREER_CHANGE"
	LifeChangeFloatingRateIncrease = "FLOATING_RATE_INCREASE"
	LifeChangeHighInflation      = "HIGH_INFLATION"
)
