package aggregate

import (
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
)

func TestCanWriteOffAutomatic(t *testing.T) {
	tests := []struct {
		name             string
		state            valueobject.AccountState
		daysInArrears    int
		defaultThreshold int
		want             bool
	}{
		{
			name:             "Active account - cannot write off",
			state:            valueobject.AccountStateActive,
			daysInArrears:    300,
			defaultThreshold: 90,
			want:             false,
		},
		{
			name:             "Default account below threshold - cannot write off",
			state:            valueobject.AccountStateDefault,
			daysInArrears:    269,
			defaultThreshold: 90,
			want:             false,
		},
		{
			name:             "Default account at threshold - qualifies for write off",
			state:            valueobject.AccountStateDefault,
			daysInArrears:    270,
			defaultThreshold: 90,
			want:             true,
		},
		{
			name:             "Default account above threshold - qualifies for write off",
			state:            valueobject.AccountStateDefault,
			daysInArrears:    300,
			defaultThreshold: 90,
			want:             true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CanWriteOffAutomatic(tt.state, tt.daysInArrears, tt.defaultThreshold)
			if got != tt.want {
				t.Errorf("CanWriteOffAutomatic() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCanWriteOffManual(t *testing.T) {
	tests := []struct {
		name    string
		state   valueobject.AccountState
		wantErr bool
	}{
		{
			name:    "Default state qualifies for manual write-off",
			state:   valueobject.AccountStateDefault,
			wantErr: false,
		},
		{
			name:    "Active state does not qualify",
			state:   valueobject.AccountStateActive,
			wantErr: true,
		},
		{
			name:    "Frozen state does not qualify",
			state:   valueobject.AccountStateFrozen,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CanWriteOffManual(tt.state)
			if (err != nil) != tt.wantErr {
				t.Errorf("CanWriteOffManual() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCanFreeze(t *testing.T) {
	tests := []struct {
		name    string
		state   valueobject.AccountState
		wantErr bool
	}{
		{
			name:    "Active account can be frozen",
			state:   valueobject.AccountStateActive,
			wantErr: false,
		},
		{
			name:    "Arrears account can be frozen",
			state:   valueobject.AccountStateInArrears,
			wantErr: false,
		},
		{
			name:    "Already frozen account returns error",
			state:   valueobject.AccountStateFrozen,
			wantErr: true,
		},
		{
			name:    "Closed account cannot be frozen",
			state:   valueobject.AccountStateClosed,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CanFreeze(tt.state)
			if (err != nil) != tt.wantErr {
				t.Errorf("CanFreeze() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestQualifiesForDefault(t *testing.T) {
	tests := []struct {
		name             string
		state            valueobject.AccountState
		daysPastDue      int
		defaultThreshold int
		want             bool
	}{
		{
			name:             "Active under threshold",
			state:            valueobject.AccountStateActive,
			daysPastDue:      80,
			defaultThreshold: 90,
			want:             false,
		},
		{
			name:             "Active over threshold",
			state:            valueobject.AccountStateActive,
			daysPastDue:      91,
			defaultThreshold: 90,
			want:             true,
		},
		{
			name:             "Already in default",
			state:            valueobject.AccountStateDefault,
			daysPastDue:      95,
			defaultThreshold: 90,
			want:             false,
		},
		{
			name:             "Frozen account over threshold - does not default while frozen",
			state:            valueobject.AccountStateFrozen,
			daysPastDue:      95,
			defaultThreshold: 90,
			want:             false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := QualifiesForDefault(tt.state, tt.daysPastDue, tt.defaultThreshold)
			if got != tt.want {
				t.Errorf("QualifiesForDefault() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCanUnfreeze(t *testing.T) {
	tests := []struct {
		name    string
		state   valueobject.AccountState
		wantErr bool
	}{
		{
			name:    "Frozen account can be unfrozen",
			state:   valueobject.AccountStateFrozen,
			wantErr: false,
		},
		{
			name:    "Active account cannot be unfrozen",
			state:   valueobject.AccountStateActive,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CanUnfreeze(tt.state)
			if (err != nil) != tt.wantErr {
				t.Errorf("CanUnfreeze() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestIsPastArrearsTolerance(t *testing.T) {
	tests := []struct {
		name            string
		daysPastDue     int
		tolerancePeriod int
		want            bool
	}{
		{
			name:            "Past due days under tolerance",
			daysPastDue:     2,
			tolerancePeriod: 3,
			want:            false,
		},
		{
			name:            "Past due days equal to tolerance",
			daysPastDue:     3,
			tolerancePeriod: 3,
			want:            false,
		},
		{
			name:            "Past due days over tolerance",
			daysPastDue:     4,
			tolerancePeriod: 3,
			want:            true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsPastArrearsTolerance(tt.daysPastDue, tt.tolerancePeriod)
			if got != tt.want {
				t.Errorf("IsPastArrearsTolerance() = %v, want %v", got, tt.want)
			}
		})
	}
}

