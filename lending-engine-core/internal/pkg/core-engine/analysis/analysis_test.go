package analysis

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// ─── helpers ────────────────────────────────────────────────────────────────

func intPtr(v int) *int   { return &v }
func boolPtr(v bool) *bool { return &v }

// emptySoft returns a zero SoftFactors to keep legacy calls clean.
var emptySoft = SoftFactors{}

// ─── CalculateConfidence ────────────────────────────────────────────────────

func TestCalculateConfidence(t *testing.T) {
	age := 30
	hasEF := true

	t.Run("High confidence when everything filled (PREVIEW, no soft expected)", func(t *testing.T) {
		res := CalculateConfidence("PERMANENT", &age, "MARRIED", &hasEF, "STABLE", true, true, emptySoft, "PREVIEW")
		assert.Equal(t, "HIGH", res.Level)
		assert.Contains(t, res.MissingFactors, "credit_history")
		assert.Contains(t, res.MissingFactors, "bank_statement")
		assert.Equal(t, 2, len(res.MissingFactors), "PREVIEW: soft factors must not appear in missing_factors")
	})

	t.Run("Medium confidence when employment_type missing", func(t *testing.T) {
		res := CalculateConfidence("", &age, "MARRIED", &hasEF, "STABLE", true, true, emptySoft, "PREVIEW")
		assert.Equal(t, "MEDIUM", res.Level)
		assert.Contains(t, res.MissingFactors, "employment_type")
	})

	t.Run("Low confidence when employment_type missing and down_payment implicit", func(t *testing.T) {
		res := CalculateConfidence("", &age, "MARRIED", &hasEF, "STABLE", false, true, emptySoft, "PREVIEW")
		assert.Equal(t, "LOW", res.Level)
	})

	t.Run("Medium confidence when marital_status missing", func(t *testing.T) {
		res := CalculateConfidence("PERMANENT", &age, "", &hasEF, "STABLE", true, true, emptySoft, "PREVIEW")
		assert.Equal(t, "MEDIUM", res.Level)
		assert.Contains(t, res.MissingFactors, "marital_status")
	})

	// ── Backward compatibility: identical result without soft factors ──────
	t.Run("Backward compat: FULL with all legacy fields filled, no soft → same level as before + 4 extra missing", func(t *testing.T) {
		res := CalculateConfidence("PERMANENT", &age, "MARRIED", &hasEF, "STABLE", true, true, emptySoft, "FULL")
		assert.Equal(t, "HIGH", res.Level)
		// Soft factors not filled → appear in missing_factors for FULL
		assert.Contains(t, res.MissingFactors, "dependents")
		assert.Contains(t, res.MissingFactors, "life_changes")
		assert.Contains(t, res.MissingFactors, "location_preference")
		assert.Contains(t, res.MissingFactors, "move_in_timeline")
	})

	t.Run("FULL with all soft factors filled → no soft fields in missing_factors", func(t *testing.T) {
		dep := 2
		soft := SoftFactors{
			Dependents:         &dep,
			LifeChanges:        []string{LifeChangePlanningChildren},
			LocationPreference: "JAKARTA",
			MoveInTimeline:     "6_12_MONTHS",
		}
		res := CalculateConfidence("PERMANENT", &age, "MARRIED", &hasEF, "STABLE", true, true, soft, "FULL")
		assert.Equal(t, "HIGH", res.Level)
		assert.NotContains(t, res.MissingFactors, "dependents")
		assert.NotContains(t, res.MissingFactors, "life_changes")
		assert.NotContains(t, res.MissingFactors, "location_preference")
		assert.NotContains(t, res.MissingFactors, "move_in_timeline")
	})

	t.Run("PREVIEW with soft factors provided → ignored (no soft in missing)", func(t *testing.T) {
		// Even when soft factors are empty, PREVIEW should NOT add them to missing
		res := CalculateConfidence("PERMANENT", &age, "MARRIED", &hasEF, "STABLE", true, true, emptySoft, "PREVIEW")
		assert.NotContains(t, res.MissingFactors, "dependents")
		assert.NotContains(t, res.MissingFactors, "life_changes")
		assert.NotContains(t, res.MissingFactors, "location_preference")
		assert.NotContains(t, res.MissingFactors, "move_in_timeline")
	})
}

// ─── CalculateAssumptions ───────────────────────────────────────────────────

func TestCalculateAssumptions(t *testing.T) {
	t.Run("Backward compat: Explicit Down Payment and Rate, no soft", func(t *testing.T) {
		res := CalculateAssumptions("KPR", true, true, nil, "", false, emptySoft)
		assert.Contains(t, res, "Estimasi biaya notaris/BPHTB berdasarkan rata-rata umum — angka aktual dapat berbeda")
		assert.Contains(t, res, "Riwayat kredit (SLIK OJK / BI Checking) belum diperhitungkan")
		assert.NotContains(t, res, "DP diasumsikan 20% dari harga properti")
		assert.NotContains(t, res, "Bunga mengikuti rata-rata produk KPR saat ini")
	})

	t.Run("Backward compat: Implicit Down Payment and Rate, no soft", func(t *testing.T) {
		res := CalculateAssumptions("KTA", false, false, nil, "", false, emptySoft)
		assert.Contains(t, res, "DP diasumsikan 20% dari harga properti")
		assert.Contains(t, res, "Bunga mengikuti rata-rata produk KTA saat ini")
		assert.Contains(t, res, "Riwayat kredit (SLIK OJK / BI Checking) belum diperhitungkan")
		assert.NotContains(t, res, "Estimasi biaya notaris/BPHTB berdasarkan rata-rata umum — angka aktual dapat berbeda")
	})

	t.Run("Backward compat: Syariah tiered loan, no soft", func(t *testing.T) {
		dur := 36
		res := CalculateAssumptions("KPR", true, false, []RateScheduleItem{
			{Rate: "0.0400", DurationMonths: &dur},
			{Rate: "0.1100", DurationMonths: nil},
		}, "BSI", true, emptySoft)
		assert.Contains(t, res, "Margin mengikuti skema KPR BSI saat ini")
		assert.Contains(t, res, "Margin diasumsikan berjenjang: akad flat 4% tahun 1-3, review berkala ~11% setelahnya")
	})

	t.Run("Soft: dependents > 0 adds assumption", func(t *testing.T) {
		dep := 2
		soft := SoftFactors{Dependents: &dep}
		res := CalculateAssumptions("KPR", true, true, nil, "", false, soft)
		assert.Contains(t, res, "Simulasi belum memperhitungkan biaya tambahan untuk 2 tanggungan keluarga")
	})

	t.Run("Soft: dependents == 0 does NOT add assumption", func(t *testing.T) {
		dep := 0
		soft := SoftFactors{Dependents: &dep}
		res := CalculateAssumptions("KPR", true, true, nil, "", false, soft)
		for _, a := range res {
			assert.NotContains(t, a, "tanggungan keluarga")
		}
	})

	t.Run("Soft: dependents >= 4 uses '4 atau lebih' label", func(t *testing.T) {
		dep := 4
		soft := SoftFactors{Dependents: &dep}
		res := CalculateAssumptions("KPR", true, true, nil, "", false, soft)
		assert.Contains(t, res, "Simulasi belum memperhitungkan biaya tambahan untuk 4 atau lebih tanggungan keluarga")
	})

	t.Run("Soft: PLANNING_CHILDREN adds child-related assumption", func(t *testing.T) {
		soft := SoftFactors{LifeChanges: []string{LifeChangePlanningChildren}}
		res := CalculateAssumptions("KPR", true, true, nil, "", false, soft)
		found := false
		for _, a := range res {
			if len(a) > 20 && a[:20] == "Rencana memiliki ana" {
				found = true
			}
		}
		assert.True(t, found, "PLANNING_CHILDREN assumption should appear")
	})

	t.Run("Soft: CAREER_CHANGE adds career assumption", func(t *testing.T) {
		soft := SoftFactors{LifeChanges: []string{LifeChangeCareerChange}}
		res := CalculateAssumptions("KPR", true, true, nil, "", false, soft)
		found := false
		for _, a := range res {
			if len(a) > 16 && a[:16] == "Rencana ganti ka" {
				found = true
			}
		}
		assert.True(t, found, "CAREER_CHANGE assumption should appear")
	})

	t.Run("Soft: location_preference echoed as informational", func(t *testing.T) {
		soft := SoftFactors{LocationPreference: "JAKARTA"}
		res := CalculateAssumptions("KPR", true, true, nil, "", false, soft)
		found := false
		for _, a := range res {
			if len(a) > 20 && a[:20] == "Preferensi lokasi: J" {
				found = true
			}
		}
		assert.True(t, found, "location_preference assumption should appear")
	})

	t.Run("Soft: move_in_timeline echoed as informational", func(t *testing.T) {
		soft := SoftFactors{MoveInTimeline: "6_12_MONTHS"}
		res := CalculateAssumptions("KPR", true, true, nil, "", false, soft)
		found := false
		for _, a := range res {
			if len(a) > 27 && a[:27] == "Target realisasi pembiayaan" {
				found = true
			}
		}
		assert.True(t, found, "move_in_timeline assumption should appear")
	})
}

// ─── HouseholdShockScenario ─────────────────────────────────────────────────

func TestHouseholdShockTriggered(t *testing.T) {
	t.Run("Not triggered when dependents=0 and life_changes empty", func(t *testing.T) {
		dep := 0
		assert.False(t, HouseholdShockTriggered(SoftFactors{Dependents: &dep}))
	})

	t.Run("Not triggered when dependents nil and life_changes nil", func(t *testing.T) {
		assert.False(t, HouseholdShockTriggered(emptySoft))
	})

	t.Run("Triggered when dependents > 0", func(t *testing.T) {
		dep := 1
		assert.True(t, HouseholdShockTriggered(SoftFactors{Dependents: &dep}))
	})

	t.Run("Triggered when life_changes non-empty", func(t *testing.T) {
		assert.True(t, HouseholdShockTriggered(SoftFactors{LifeChanges: []string{LifeChangePlanningChildren}}))
	})
}

func TestCalculateHouseholdShock(t *testing.T) {
	softEmpty := SoftFactors{}
	t.Run("Returns nil when thp=0", func(t *testing.T) {
		assert.Nil(t, CalculateHouseholdShock(0, 0, 0, "KPR", softEmpty, "MARRIED"))
	})

	t.Run("DBR higher than base due to additional expense", func(t *testing.T) {
		hh := CalculateHouseholdShock(10_000_000, 500_000, 3_000_000, "KPR", softEmpty, "MARRIED")
		assert.NotNil(t, hh)
		assert.Equal(t, "15%", hh.ExpenseIncreasePercent)
		assert.Equal(t, "50.0", hh.DBRPercent)
		assert.NotEmpty(t, hh.Status)
		assert.NotEmpty(t, hh.Note)
	})
}

// ─── AdvisoryNotes ──────────────────────────────────────────────────────────

func TestGenerateAdvisoryNotes(t *testing.T) {
	t.Run("Returns nil when no trigger", func(t *testing.T) {
		ef := true
		notes := GenerateAdvisoryNotes(&ef, emptySoft, "PERMANENT", "STABLE", nil, "Aman", "")
		assert.Nil(t, notes, "advisory_notes must be nil (omitempty) when no trigger")
	})

	t.Run("Returns advisory when has_emergency_fund=false", func(t *testing.T) {
		ef := false
		notes := GenerateAdvisoryNotes(&ef, emptySoft, "PERMANENT", "STABLE", nil, "Aman", "MARRIED")
		assert.NotNil(t, notes)
	})

	t.Run("Returns advisory when has_emergency_fund=false AND life_changes non-empty", func(t *testing.T) {
		ef := false
		soft := SoftFactors{LifeChanges: []string{LifeChangePlanningChildren}}
		notes := GenerateAdvisoryNotes(&ef, soft, "PERMANENT", "STABLE", nil, "Aman", "MARRIED")
		assert.NotNil(t, notes)
		assert.GreaterOrEqual(t, len(notes), 1)
	})

	t.Run("Returns advisory when has_emergency_fund nil AND life_changes non-empty", func(t *testing.T) {
		soft := SoftFactors{LifeChanges: []string{LifeChangeCareerChange}}
		notes := GenerateAdvisoryNotes(nil, soft, "PERMANENT", "STABLE", nil, "Aman", "MARRIED")
		assert.NotNil(t, notes)
	})

	t.Run("Returns advisory for dependents >= 4", func(t *testing.T) {
		dep := 4
		ef := true
		soft := SoftFactors{Dependents: &dep}
		notes := GenerateAdvisoryNotes(&ef, soft, "PERMANENT", "STABLE", nil, "Aman", "MARRIED")
		assert.NotNil(t, notes)
		assert.GreaterOrEqual(t, len(notes), 1)
	})

	t.Run("Returns nil for dependents < 4, no other triggers", func(t *testing.T) {
		dep := 0
		ef := true
		soft := SoftFactors{Dependents: &dep}
		notes := GenerateAdvisoryNotes(&ef, soft, "PERMANENT", "STABLE", nil, "Aman", "")
		assert.Nil(t, notes)
	})
}
