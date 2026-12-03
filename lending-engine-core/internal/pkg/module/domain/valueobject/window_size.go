package valueobject

type WindowSize string

const (
	WindowSizeMinute WindowSize = "MINUTE"
	WindowSizeHour   WindowSize = "HOUR"
	WindowSizeDay    WindowSize = "DAY"
)

var WindowSizes = []WindowSize{
	WindowSizeMinute,
	WindowSizeHour,
	WindowSizeDay,
}

func (v WindowSize) Valid() bool {
	for _, value := range WindowSizes {
		if v == value {
			return true
		}
	}
	return false
}

func (v WindowSize) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}
