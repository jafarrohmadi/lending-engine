package decimal

import "strconv"

// FormatDecimal formats a float64 to a string with 4 decimal places
func FormatDecimal(v float64) string {
	return strconv.FormatFloat(v, 'f', 4, 64)
}

// ParseDecimal safely parses a string to float64, returning 0 if empty or invalid
func ParseDecimal(v string) float64 {
	if v == "" {
		return 0
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return 0
	}
	return f
}
