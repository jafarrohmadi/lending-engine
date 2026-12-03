package analysis

import (
	"fmt"
	"strconv"
	"strings"
)

// HouseholdShockScenario models the effect of a household expense increase on DBR.
// Appears in stress_test ONLY when triggered (dependents > 0 OR life_changes non-empty OR single marital status),
// and ONLY for report_depth == "FULL".
type HouseholdShockScenario struct {
	ExpenseIncreasePercent string `json:"expense_increase_percent"`
	Note                   string `json:"note"`
	DBRPercent             string `json:"dbr_percent"`
	Status                 string `json:"status"`
}

// HouseholdShockTriggered returns true when household_shock_scenario should be computed.
func HouseholdShockTriggered(soft SoftFactors) bool {
	hasDependents := soft.Dependents != nil && *soft.Dependents > 0
	hasLifeChanges := len(soft.LifeChanges) > 0
	return hasDependents || hasLifeChanges
}

// CalculateHouseholdShock computes the DBR impact if household expenses rise by
// a dynamic proxy percentage based on dependents, marital status (single potential marriage), and planned life changes.
func CalculateHouseholdShock(
	thp float64, // take_home_pay
	existingMonthlyDebt float64,
	worstTierPMT float64,
	loanCategory string,
	soft SoftFactors,
	maritalStatus string,
) *HouseholdShockScenario {
	if thp <= 0 {
		return nil
	}

	baseProxyRate := 0.15
	var shockReasons []string

	// Factor 1: Dependents
	if soft.Dependents != nil && *soft.Dependents > 0 {
		depCount := *soft.Dependents
		depRate := 0.08 + float64(depCount)*0.07 // 1 dep = 15%, 2 dep = 22%, 3 dep = 29%, 4+ dep = 35%
		if depRate > 0.35 {
			depRate = 0.35
		}
		baseProxyRate = depRate
		shockReasons = append(shockReasons, fmt.Sprintf("%d tanggungan keluarga", depCount))
	}

	// Factor 2: Single Marital Status (Potential Future Marriage & Household Creation)
	mUpper := strings.ToUpper(maritalStatus)
	if mUpper == "SINGLE" || mUpper == "LAJANG" || mUpper == "BELUM_MENIKAH" {
		baseProxyRate += 0.05
		shockReasons = append(shockReasons, "potensi transisi pengeluaran rencana menikah & pembentukan rumah tangga baru (+5%)")
	}

	// Factor 3: Life Changes (e.g. anak sekolah, anak lahir, karir, pindah rumah)
	if len(soft.LifeChanges) > 0 {
		for _, lc := range soft.LifeChanges {
			switch lc {
			case LifeChangePlanningChildren, "HADIR_ANAK", "ANAK_BARU", "TAMBAH_ANAK":
				baseProxyRate += 0.08
				shockReasons = append(shockReasons, "rencana kelahiran/kebutuhan anak (+8%)")
			case "ANAK_SEKOLAH", "MASUK_SEKOLAH", "BIAYA_SEKOLAH", "PENDIDIKAN_ANAK", "PENDIDIKAN":
				baseProxyRate += 0.10
				shockReasons = append(shockReasons, "estimasi biaya masuk sekolah & pendidikan anak (+10%)")
			case LifeChangeCareerChange, "PINDAH_KERJA":
				baseProxyRate += 0.05
				shockReasons = append(shockReasons, "potensi transisi pengeluaran ganti karir (+5%)")
			case "PINDAH_RUMAH", "RELOCATION":
				baseProxyRate += 0.07
				shockReasons = append(shockReasons, "estimasi biaya pindahan & perlengkapan rumah (+7%)")
			}
		}
	}

	if baseProxyRate > 0.50 {
		baseProxyRate = 0.50
	}

	additionalExpense := baseProxyRate * thp
	shockDBR := ((existingMonthlyDebt + additionalExpense + worstTierPMT) / thp) * 100.0
	shockStatus, _ := ScoreFromDBR(shockDBR, loanCategory)

	reasonText := "faktor tanggungan dan rencana kehidupan"
	if len(shockReasons) > 0 {
		reasonText = strings.Join(shockReasons, ", ")
	}

	var formattedExpense []string
	cleanNum := fmt.Sprintf("%.0f", additionalExpense)
	for i, c := range cleanNum {
		if i > 0 && (len(cleanNum)-i)%3 == 0 {
			formattedExpense = append(formattedExpense, ".")
		}
		formattedExpense = append(formattedExpense, string(c))
	}
	additionalExpenseStr := "Rp " + strings.Join(formattedExpense, "")

	return &HouseholdShockScenario{
		ExpenseIncreasePercent: fmt.Sprintf("%.0f%%", baseProxyRate*100),
		Note: fmt.Sprintf(
			"Simulasi jika pengeluaran rutin melonjak +%.0f%% (tambahan %s/bulan) akibat %s.",
			baseProxyRate*100,
			additionalExpenseStr,
			reasonText,
		),
		DBRPercent: strconv.FormatFloat(shockDBR, 'f', 1, 64),
		Status:     shockStatus,
	}
}

// GenerateAdvisoryNotes returns plain-text narrative advisories triggered by
// specific soft-factor conditions.
func GenerateAdvisoryNotes(
	hasEmergencyFund *bool,
	soft SoftFactors,
	empType string,
	incStab string,
	age *int,
	status string,
	maritalStatus string,
) []string {
	var notes []string

	noFund := hasEmergencyFund == nil || !*hasEmergencyFund
	if noFund {
		notes = append(notes, "Pertimbangkan membangun dana darurat (minimal 3–6× pengeluaran bulanan) sebelum menambah kewajiban cicilan. Tanpa buffer ini, angsuran menjadi beban pertama yang terancam jika arus kas terganggu.")
	}

	// Marital Status Advisory (Lajang vs Menikah)
	mUpper := strings.ToUpper(maritalStatus)
	if mUpper == "SINGLE" || mUpper == "LAJANG" || mUpper == "BELUM_MENIKAH" {
		notes = append(notes, "Sebagai pengaju berstatus Lajang (Single), terdapat potensi perubahan struktur pengeluaran dan lonjakan kebutuhan hidup saat rencana menikah atau pembentukan rumah tangga baru terjadi di masa mendatang (biaya resepsi, akomodasi rumah tangga, & tanggungan baru). Disarankan menjaga rasio angsuran tetap konservatif (<30% THP) agar memiliki fleksibilitas arus kas saat berkeluarga.")
	} else if strings.Contains(mUpper, "MENIKAH") || strings.Contains(mUpper, "MARRIED") {
		notes = append(notes, "Sebagai pengaju berstatus Menikah, pastikan beban angsuran bulanan telah disepakati bersama pasangan dan memperhitungkan stabilitas gabungan arus kas rumah tangga secara keseluruhan.")
	}

	// Employment Type Advisory
	empUpper := strings.ToUpper(empType)
	if empUpper == "CONTRACT" || empUpper == "FREELANCE" || empUpper == "SELF_EMPLOYED" {
		notes = append(notes, "Status pekerjaan non-permanen (Kontrak / Freelance / Usaha Mandiri) memiliki variabilitas penerimaan. Disarankan memperbesar dana darurat minimal 6–12× pengeluaran bulanan serta menyiapkan kelengkapan mutasi rekening 6 bulan terakhir.")
	}

	// Income Stability Advisory
	incUpper := strings.ToUpper(incStab)
	if incUpper == "VARIABLE" || incUpper == "UNSTABLE" || incUpper == "COMMISSION_BASED" {
		notes = append(notes, "Penghasilan berfluktuasi atau kurang stabil (Variatif/Kurang Stabil) memiliki risiko penurunan arus kas saat masa sepi insentif/transaksi. Selalu patokan batasan angsuran pada pendapatan minimum (worst-case baseline).")
	}

	// Age Advisory
	if age != nil && *age >= 45 {
		notes = append(notes, fmt.Sprintf("Pada usia %d tahun, sisa masa produktif sebelum pensiun perlu diperhitungkan. Pastikan tenor pinjaman yang dipilih selesai sebelum usia pensiun (maks. 55-60 tahun) atau menyiapkan sumber pelunasan dari dana pensiun.", *age))
	}

	// Dependents Advisory
	if soft.Dependents != nil && *soft.Dependents > 0 {
		dep := *soft.Dependents
		notes = append(notes, fmt.Sprintf("Dengan %d tanggungan keluarga, biaya hidup bulanan memiliki variabilitas tinggi. Pastikan alokasi anggaran kebutuhan pokok rumah tangga tidak terdesak oleh cicilan pinjaman.", dep))
	}

	// Education & Childbirth Advisory
	for _, lc := range soft.LifeChanges {
		if lc == "ANAK_SEKOLAH" || lc == "MASUK_SEKOLAH" || lc == "BIAYA_SEKOLAH" || lc == "PENDIDIKAN_ANAK" || lc == "PENDIDIKAN" {
			notes = append(notes, "Rencana biaya pendidikan / anak masuk sekolah berpotensi meningkatkan pengeluaran bulanan secara signifikan (uang pangkal & SPP). Disarankan menyiapkan alokasi tabungan pendidikan terpisah sebelum mengambil pinjaman jangka panjang.")
		}
		if lc == LifeChangePlanningChildren || lc == "HADIR_ANAK" || lc == "ANAK_BARU" {
			notes = append(notes, "Rencana memiliki/menambah anak akan meningkatkan pengeluaran rutin (persalinan, medis, dan perlengkapan anak). Pastikan mengalokasikan buffer arus kas minimal 15–20% dari pendapatan bulanan.")
		}
	}

	// Decision Advisory: Renting First (Sewa Dulu)
	if status == "Waspada" || status == "Berisiko" {
		notes = append(notes, "Keputusan Keuangan Strategis: Karena porsi beban cicilan saat ini masih berisiko tinggi (Waspada/Berisiko), KEPUTUSAN TERBAIK ADALAH SEWA PROPERTI TERLEBIH DAHULU selama 12–24 bulan. Manfaatkan waktu tersebut untuk mengumpulkan uang muka (DP 20-30%) sehingga DBR berada pada kondisi AMAN (<30%) saat pengajuan resmi.")
	}

	if len(notes) == 0 {
		return nil
	}
	return notes
}
