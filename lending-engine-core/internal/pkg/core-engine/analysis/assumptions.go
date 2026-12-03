package analysis

import (
	"fmt"
	"strconv"
	"strings"
)

// CalculateAssumptions generates localized financial calculation assumptions dynamically.
// soft contains the 4 new lifecycle factors; their assumptions are appended only when non-empty.
func CalculateAssumptions(
	loanCategory string,
	downPaymentIsExplicit bool,
	rateIsExplicit bool,
	rateSchedule []RateScheduleItem,
	bankName string,
	isSyariah bool,
	soft SoftFactors,
) []string {
	var assumptions []string

	termBunga := "Bunga"
	if isSyariah {
		termBunga = "Margin"
	}

	if !downPaymentIsExplicit {
		assumptions = append(assumptions, "DP diasumsikan 20% dari harga properti")
	}

	if !rateIsExplicit {
		cat := loanCategory
		if cat == "" {
			cat = "KPR"
		}
		if len(rateSchedule) > 1 {
			// Tiered rate schedule assumption
			firstTierRate, _ := strconv.ParseFloat(rateSchedule[0].Rate, 64)
			lastTierRate, _ := strconv.ParseFloat(rateSchedule[len(rateSchedule)-1].Rate, 64)
			firstTierDur := 0
			if rateSchedule[0].DurationMonths != nil {
				firstTierDur = *rateSchedule[0].DurationMonths
			}
			durYears := float64(firstTierDur) / 12.0

			termFixed := "fixed"
			termFloating := "floating"
			if isSyariah {
				termFixed = "akad flat"
				termFloating = "review berkala"
			}

			var durStr string
			if durYears == float64(int(durYears)) {
				durStr = fmt.Sprintf("%d", int(durYears))
			} else {
				durStr = fmt.Sprintf("%.1f", durYears)
			}

			cleanBank := formatBankDisplayName(bankName)
			var bnkPrefix string
			if cleanBank != "" {
				bnkPrefix = fmt.Sprintf(" %s", cleanBank)
			}

			assumptions = append(assumptions, fmt.Sprintf("%s mengikuti skema KPR%s saat ini", termBunga, bnkPrefix))
			firstTierRatePct := formatRatePercent(firstTierRate)
			lastTierRatePct := formatRatePercent(lastTierRate)
			assumptions = append(assumptions, fmt.Sprintf("%s diasumsikan berjenjang: %s %s tahun 1-%s, %s ~%s setelahnya",
				termBunga, termFixed, firstTierRatePct, durStr, termFloating, lastTierRatePct))
		} else {
			assumptions = append(assumptions, fmt.Sprintf("%s mengikuti rata-rata produk %s saat ini", termBunga, cat))
		}
	}

	if loanCategory == "KPR" || loanCategory == "" {
		assumptions = append(assumptions, "Estimasi biaya notaris/BPHTB berdasarkan rata-rata umum — angka aktual dapat berbeda")
	}

	assumptions = append(assumptions, "Riwayat kredit (SLIK OJK / BI Checking) belum diperhitungkan")

	// --- Soft-factor assumptions (appended only when provided) ---

	// dependents > 0: note that their additional costs are not modeled numerically
	if soft.Dependents != nil && *soft.Dependents > 0 {
		n := *soft.Dependents
		var label string
		if n >= 4 {
			label = "4 atau lebih"
		} else {
			label = strconv.Itoa(n)
		}
		assumptions = append(assumptions,
			fmt.Sprintf("Simulasi belum memperhitungkan biaya tambahan untuk %s tanggungan keluarga", label))
	}

	// life_changes: per-event assumption text (no numeric claim)
	for _, lc := range soft.LifeChanges {
		switch lc {
		case LifeChangePlanningChildren:
			assumptions = append(assumptions,
				"Rencana memiliki anak berpotensi meningkatkan pengeluaran rumah tangga secara signifikan (biaya kelahiran, pendidikan, kebutuhan anak) — belum diperhitungkan dalam simulasi ini")
		case LifeChangeCareerChange:
			assumptions = append(assumptions,
				"Rencana ganti karir berpotensi memengaruhi stabilitas dan jumlah pendapatan dalam periode transisi — simulasi menggunakan pendapatan saat ini sebagai asumsi tetap")
		case LifeChangeFloatingRateIncrease:
			assumptions = append(assumptions,
				"Risiko kenaikan bunga floating sudah tercermin dalam stress test ketahanan bunga di laporan ini")
		case LifeChangeHighInflation:
			assumptions = append(assumptions,
				"Simulasi tidak memodelkan dampak inflasi terhadap daya beli — biaya hidup riil dapat meningkat di luar estimasi ini")
		}
	}

	// location_preference: echo as informational context, no numeric claim
	if soft.LocationPreference != "" {
		locationLabel := locationLabel(soft.LocationPreference)
		assumptions = append(assumptions,
			fmt.Sprintf("Preferensi lokasi: %s — analisis tidak menyertakan data biaya hidup regional spesifik", locationLabel))
	}

	// move_in_timeline: echo as informational context, no numeric claim
	if soft.MoveInTimeline != "" {
		timelineLabel := timelineLabel(soft.MoveInTimeline)
		assumptions = append(assumptions,
			fmt.Sprintf("Target realisasi pembiayaan: %s", timelineLabel))
	}

	return assumptions
}

func formatRatePercent(r float64) string {
	pct := r * 100.0
	val := fmt.Sprintf("%.2f", pct)
	val = strings.TrimSuffix(val, ".00")
	if strings.Contains(val, ".") {
		val = strings.TrimRight(val, "0")
	}
	return val + "%"
}

func formatBankDisplayName(name string) string {
	if name == "" {
		return ""
	}
	s := strings.ReplaceAll(name, "_", " ")
	words := strings.Fields(s)
	for i, w := range words {
		upperW := strings.ToUpper(w)
		if upperW == "BCA" || upperW == "BRI" || upperW == "BNI" || upperW == "MANDIRI" || upperW == "BTN" || upperW == "CIMB" || upperW == "OCBC" || upperW == "DANAMON" || upperW == "PERMATA" || upperW == "MAYBANK" || upperW == "PANIN" || upperW == "BSI" {
			words[i] = upperW
		} else if strings.ToLower(w) == "fixed" {
			words[i] = "Fixed"
		} else if strings.ToLower(w) == "pembelian" {
			words[i] = "Pembelian"
		} else {
			words[i] = strings.Title(strings.ToLower(w))
		}
	}
	return strings.Join(words, " ")
}

// locationLabel maps location enum to human-readable Indonesian text.
func locationLabel(loc string) string {
	switch strings.ToUpper(loc) {
	case "JAKARTA":
		return "Jakarta / Jabodetabek"
	case "SURABAYA":
		return "Surabaya / Jawa Timur"
	case "BANDUNG":
		return "Bandung / Jawa Barat"
	default:
		return strings.ReplaceAll(strings.Title(strings.ToLower(loc)), "_", " ")
	}
}

// timelineLabel maps move_in_timeline enum to human-readable Indonesian text.
func timelineLabel(t string) string {
	switch strings.ToUpper(t) {
	case "IMMEDIATE", "IMMEDIATELY", "SEGERA":
		return "Segera (1–3 bulan ke depan)"
	case "LESS_THAN_6_MONTHS":
		return "Kurang dari 6 bulan"
	case "6_12_MONTHS":
		return "6–12 bulan ke depan"
	case "MORE_THAN_12_MONTHS":
		return "Lebih dari 12 bulan ke depan"
	default:
		return strings.ReplaceAll(strings.Title(strings.ToLower(t)), "_", " ")
	}
}
