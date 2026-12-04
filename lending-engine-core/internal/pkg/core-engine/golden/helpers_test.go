package golden

import "strconv"

func fmt4(v float64) string { return strconv.FormatFloat(v, 'f', 4, 64) }

func parse(s string) float64 { v, _ := strconv.ParseFloat(s, 64); return v }
