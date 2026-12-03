package analysis

import "fmt"

const (
	dbrWaspada  = 35.0
	dbrBerisiko = 45.0
)

// ScoreFromDBR returns status ("Aman" | "Waspada" | "Berisiko") and main reason text.
func ScoreFromDBR(dbr float64, category string) (string, string) {
	cat := category
	if cat == "" {
		cat = "KPR"
	}

	var reasonAman, reasonWaspada, reasonBerisiko string

	switch cat {
	case "KPR":
		reasonAman = "Total cicilan Anda (%.1f%% dari penghasilan) berada dalam kisaran rasio cicilan yang secara umum digunakan dalam penilaian kemampuan pembayaran."
		reasonWaspada = "Total cicilan Anda (%.1f%% dari penghasilan) berada di antara 35–45%%, mendekati batas maksimal rasio utang sehat perbankan."
		reasonBerisiko = "Total cicilan Anda (%.1f%% dari penghasilan) melebihi batas aman perbankan 45%% dari penghasilan bulanan Anda."
	default:
		reasonAman = "Total cicilan Anda (%.1f%% dari penghasilan) berada dalam kisaran rasio cicilan yang secara umum digunakan dalam penilaian kemampuan pembayaran untuk " + cat + "."
		reasonWaspada = "Total cicilan Anda (%.1f%% dari penghasilan) berada di antara 35–45%% untuk " + cat + ", mendekati batas maksimal rasio utang sehat perbankan."
		reasonBerisiko = "Total cicilan Anda (%.1f%% dari penghasilan) melebihi batas aman perbankan 45%% dari penghasilan bulanan Anda untuk " + cat + "."
	}

	switch {
	case dbr <= dbrWaspada:
		return "Aman", fmt.Sprintf(reasonAman, dbr)
	case dbr <= dbrBerisiko:
		return "Waspada", fmt.Sprintf(reasonWaspada, dbr)
	default:
		return "Berisiko", fmt.Sprintf(reasonBerisiko, dbr)
	}
}
