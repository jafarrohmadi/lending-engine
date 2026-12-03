package analysis

type ConfidenceResponse struct {
	Level          string   `json:"level"`
	MissingFactors []string `json:"missing_factors"`
}

// CalculateConfidence evaluates the completeness of user data inputs for analysis decisions.
// soft contains the 4 new lifecycle factors; reportDepth controls whether they're evaluated
// (PREVIEW: accepted, ignored; FULL: missing ones added to missing_factors).
func CalculateConfidence(
	employmentType string,
	age *int,
	maritalStatus string,
	hasEmergencyFund *bool,
	incomeStability string,
	downPaymentIsExplicit bool,
	rateIsExplicit bool,
	soft SoftFactors,
	reportDepth string,
) ConfidenceResponse {
	missing := []string{"credit_history", "bank_statement"}

	if employmentType == "" {
		missing = append(missing, "employment_type")
	}
	if age == nil {
		missing = append(missing, "age")
	}
	if maritalStatus == "" {
		missing = append(missing, "marital_status")
	}
	if hasEmergencyFund == nil {
		missing = append(missing, "has_emergency_fund")
	}
	if incomeStability == "" {
		missing = append(missing, "income_stability")
	}

	// FULL-depth only: soft factors count toward missing_factors.
	// PREVIEW: these are accepted but not evaluated.
	if reportDepth == "FULL" {
		if soft.Dependents == nil {
			missing = append(missing, "dependents")
		}
		if soft.LifeChanges == nil {
			missing = append(missing, "life_changes")
		}
		if soft.LocationPreference == "" {
			missing = append(missing, "location_preference")
		}
		if soft.MoveInTimeline == "" {
			missing = append(missing, "move_in_timeline")
		}
	}

	level := "HIGH"

	// Lower to MEDIUM if any of: employment_type, age, marital_status, or income_stability is not filled
	if employmentType == "" || age == nil || maritalStatus == "" || incomeStability == "" {
		level = "MEDIUM"
	}

	// Lower to LOW if (down_payment_is_explicit == false OR rate_is_explicit == false) AND employment_type is not filled
	if (!downPaymentIsExplicit || !rateIsExplicit) && employmentType == "" {
		level = "LOW"
	}

	return ConfidenceResponse{
		Level:          level,
		MissingFactors: missing,
	}
}
