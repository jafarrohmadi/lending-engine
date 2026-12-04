package decimal

import (
	"testing"
)

func TestMoney_ExactArithmetic(t *testing.T) {
	if got := MustParse("0.1").Add(MustParse("0.2")); !got.Equal(MustParse("0.3")) {
		t.Fatalf("0.1 + 0.2 = %s", got)
	}
	sum := Zero()
	for i := 0; i < 1000; i++ {
		sum = sum.Add(MustParse("0.0001"))
	}
	if Format(sum) != "0.1000" {
		t.Fatalf("1000 x 0.0001 = %s", Format(sum))
	}
}

// Owner decision 2026-12-04: half-up (away from zero) at 4 decimals for stored values.
func TestRound4_HalfUp(t *testing.T) {
	cases := map[string]string{
		"1.00005":              "1.0001",
		"1.00004":              "1.0000",
		"2.00015":              "2.0002",
		"2.00025":              "2.0003", // not banker's rounding
		"-1.00005":             "-1.0001",
		"0":                    "0.0000",
		"12345678901234.56785": "12345678901234.5679",
	}
	for in, want := range cases {
		if got := Format(Round4(MustParse(in))); got != want {
			t.Errorf("Round4(%s) = %s, want %s", in, got, want)
		}
	}
}

func TestParse(t *testing.T) {
	for _, bad := range []string{"", " ", "abc", "1,5", "1.2.3", "NaN"} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("Parse(%q) should fail", bad)
		}
	}
	if v, err := Parse(" 12.5 "); err != nil || Format(v) != "12.5000" {
		t.Errorf("Parse(\" 12.5 \") = %v, %v", v, err)
	}
	if !ParseOrZero("").IsZero() || !ParseOrZero("junk").IsZero() {
		t.Error("ParseOrZero must read empty and invalid as zero")
	}
	if Format(ParseOrZero("-0.0000")) != "0.0000" {
		t.Errorf("negative zero formats as %s", Format(ParseOrZero("-0.0000")))
	}
}

func TestFormat(t *testing.T) {
	if Format(MustParse("1")) != "1.0000" || Format(MustParse("1.23456")) != "1.2346" {
		t.Fatal("Format must give 4 decimals, rounded half-up")
	}
	if FormatScale(MustParse("1234.5"), 0) != "1235" || FormatScale(MustParse("1234.4999"), 0) != "1234" {
		t.Fatal("FormatScale(0) must round half-up to whole units")
	}
	if FormatScale(MustParse("12.345"), 2) != "12.35" {
		t.Fatal("FormatScale(2)")
	}
}

func TestFormatForCurrency(t *testing.T) {
	// IDR is shown without decimals (owner decision); others with 2.
	if got := FormatForCurrency(MustParse("10500.5"), "IDR"); got != "10501" {
		t.Errorf("IDR: %s", got)
	}
	if got := FormatForCurrency(MustParse("10.005"), "USD"); got != "10.01" {
		t.Errorf("USD: %s", got)
	}
}

func TestMinMaxClamp(t *testing.T) {
	a, b := MustParse("1.5"), MustParse("2")
	if !Min(a, b).Equal(a) || !Max(a, b).Equal(b) {
		t.Fatal("min/max")
	}
	if !NonNegative(MustParse("-0.01")).IsZero() || !NonNegative(a).Equal(a) {
		t.Fatal("NonNegative")
	}
}

func TestAllocate_PartsSumExactly(t *testing.T) {
	cases := []struct {
		total   string
		weights []string
	}{
		{"100.0000", []string{"1", "1", "1"}},
		{"0.0001", []string{"1", "1"}},
		{"1000000.0000", []string{"700000", "200000", "500000"}},
		{"12345.6789", []string{"3", "7", "11", "13"}},
		{"10.0000", []string{"0", "5"}},
	}
	for _, tc := range cases {
		total := MustParse(tc.total)
		var w []Money
		for _, x := range tc.weights {
			w = append(w, MustParse(x))
		}
		parts := Allocate(total, w)
		sum := Zero()
		for _, p := range parts {
			if p.IsNegative() {
				t.Fatalf("negative part %s for %s", p, tc.total)
			}
			if !Round4(p).Equal(p) {
				t.Fatalf("part %s has more than 4 decimals", p)
			}
			sum = sum.Add(p)
		}
		if !sum.Equal(total) {
			t.Errorf("Allocate(%s, %v) sums to %s", tc.total, tc.weights, sum)
		}
	}
	if parts := Allocate(MustParse("5"), []Money{Zero(), Zero()}); !parts[0].Add(parts[1]).Equal(MustParse("5")) {
		t.Errorf("all-zero weights must still allocate the total: %v", parts)
	}
}

func TestSplitEvenly(t *testing.T) {
	parts := SplitEvenly(MustParse("10000000"), 12)
	sum := Zero()
	for _, p := range parts[:11] {
		if Format(p) != "833333.3333" {
			t.Fatalf("part %s", p)
		}
		sum = sum.Add(p)
	}
	if Format(parts[11]) != "833333.3337" || !sum.Add(parts[11]).Equal(MustParse("10000000")) {
		t.Fatalf("last part %s must absorb the remainder", parts[11])
	}
}

func TestRoundTrip(t *testing.T) {
	for _, s := range []string{"0.0000", "0.0001", "123.4567", "99999999999999.9999", "-5.5000"} {
		if Format(MustParse(s)) != s {
			t.Errorf("round trip %s -> %s", s, Format(MustParse(s)))
		}
	}
}

func TestDeprecatedAdaptersStillWork(t *testing.T) {
	if ParseDecimal("") != 0 || ParseDecimal("x") != 0 || ParseDecimal("1.5") != 1.5 {
		t.Fatal("ParseDecimal")
	}
	if FormatDecimal(1.5) != "1.5000" {
		t.Fatal("FormatDecimal")
	}
}
