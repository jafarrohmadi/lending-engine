package decimal

import (
	"encoding/json"
	"testing"
)

func TestJSONAmount_AcceptsStringsAndNumbers(t *testing.T) {
	cases := map[string]string{
		`{"amount":"1234.5"}`:             "1234.5000",
		`{"amount":1234.5}`:               "1234.5000",
		`{"amount":"0.1"}`:                "0.1000",
		`{"amount":0.30000000000000004}`:  "0.3000", // read from the text, not via float64
		`{"amount":123456789012345.6789}`: "123456789012345.6789",
		`{"amount":" 7 "}`:                "7.0000",
	}
	for body, want := range cases {
		var v struct {
			Amount JSONAmount `json:"amount"`
		}
		if err := json.Unmarshal([]byte(body), &v); err != nil {
			t.Fatalf("%s: %v", body, err)
		}
		if !v.Amount.Set || Format(v.Amount.Money) != want {
			t.Errorf("%s: got %s (set=%v), want %s", body, Format(v.Amount.Money), v.Amount.Set, want)
		}
	}
}

func TestJSONAmount_RejectsInvalid(t *testing.T) {
	for _, body := range []string{`{"amount":"abc"}`, `{"amount":""}`, `{"amount":true}`, `{"amount":[1]}`} {
		var v struct {
			Amount JSONAmount `json:"amount"`
		}
		if err := json.Unmarshal([]byte(body), &v); err == nil {
			t.Errorf("%s: expected an error", body)
		}
	}
}

func TestJSONAmount_AbsentOrNullIsNotSet(t *testing.T) {
	for _, body := range []string{`{}`, `{"amount":null}`} {
		var v struct {
			Amount JSONAmount `json:"amount"`
		}
		if err := json.Unmarshal([]byte(body), &v); err != nil {
			t.Fatalf("%s: %v", body, err)
		}
		if v.Amount.Set {
			t.Errorf("%s: should not be set", body)
		}
	}
}

func TestJSONAmount_MarshalsAsString(t *testing.T) {
	out, err := json.Marshal(struct {
		Amount JSONAmount `json:"amount"`
	}{Amount: JSONAmount{Money: MustParse("12.5"), Set: true}})
	if err != nil || string(out) != `{"amount":"12.5000"}` {
		t.Fatalf("got %s, %v", out, err)
	}
}
