package decimal

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// JSONAmount is a money field in a request body. It accepts a decimal string ("1234.50"), which
// is the documented form, and during a transition period also a JSON number (1234.5). Numbers are
// read from their text, never through float64, so no precision is lost. It marshals as a string.
// Set is false when the field is absent or null.
type JSONAmount struct {
	Money Money
	Set   bool
}

// UnmarshalJSON implements json.Unmarshaler.
func (a *JSONAmount) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if bytes.Equal(data, []byte("null")) {
		*a = JSONAmount{}
		return nil
	}
	var text string
	if len(data) > 0 && data[0] == '"' {
		if err := json.Unmarshal(data, &text); err != nil {
			return err
		}
	} else {
		var num json.Number
		if err := json.Unmarshal(data, &num); err != nil {
			return fmt.Errorf("decimal: amount must be a decimal string or number")
		}
		text = num.String()
	}
	v, err := Parse(text)
	if err != nil {
		return err
	}
	*a = JSONAmount{Money: v, Set: true}
	return nil
}

// MarshalJSON implements json.Marshaler.
func (a JSONAmount) MarshalJSON() ([]byte, error) {
	return json.Marshal(Format(a.Money))
}
