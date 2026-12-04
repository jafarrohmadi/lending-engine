package aggregate

import "github.com/crediq/core/pkg/util/decimal"

// n turns a test literal into Money.
func n(v float64) decimal.Money { return decimal.FromFloat(v) }
