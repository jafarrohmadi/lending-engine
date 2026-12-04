package aggregate

import (
	"errors"
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
)

func TestLateDetection_InstallmentSchedules(t *testing.T) {
	now := time.Now()

	t.Run("Boundary DPD test cases (tolerance = 5)", func(t *testing.T) {
		tests := []struct {
			name          string
			daysPastDue   int
			expectedState valueobject.AccountState
		}{
			{"DPD 0 is ACTIVE", 0, valueobject.AccountStateActive},
			{"DPD 1 is ACTIVE", 1, valueobject.AccountStateActive},
			{"DPD 5 is ACTIVE", 5, valueobject.AccountStateActive},
			{"DPD 6 is IN_ARREARS", 6, valueobject.AccountStateInArrears},
			{"DPD 90 is IN_ARREARS", 90, valueobject.AccountStateInArrears},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				account := &CreditAccount{
					State:                  valueobject.AccountStateActive,
					ArrearsTolerancePeriod: 5,
					DefaultDPDThreshold:    90,
				}

				var schedules []entity.InstallmentSchedule
				if tt.daysPastDue > 0 {
					dueDate := now.AddDate(0, 0, -tt.daysPastDue)
					schedules = []entity.InstallmentSchedule{
						{
							DueDate:         dueDate,
							State:           valueobject.ScheduleStatePending,
							DuePrincipalAmt: "100.00",
						},
					}
				}

				account.LateDetection(schedules, now)

				if account.DaysPastDue != tt.daysPastDue {
					t.Errorf("expected DaysPastDue %d, got %d", tt.daysPastDue, account.DaysPastDue)
				}
				if account.State != tt.expectedState {
					t.Errorf("expected State %s, got %s", tt.expectedState, account.State)
				}
			})
		}
	})

	t.Run("Boundary DPD test cases (tolerance = 0)", func(t *testing.T) {
		tests := []struct {
			name          string
			daysPastDue   int
			expectedState valueobject.AccountState
		}{
			{"DPD 0 is ACTIVE", 0, valueobject.AccountStateActive},
			{"DPD 1 is IN_ARREARS", 1, valueobject.AccountStateInArrears},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				account := &CreditAccount{
					State:                  valueobject.AccountStateActive,
					ArrearsTolerancePeriod: 0,
					DefaultDPDThreshold:    90,
				}

				var schedules []entity.InstallmentSchedule
				if tt.daysPastDue > 0 {
					dueDate := now.AddDate(0, 0, -tt.daysPastDue)
					schedules = []entity.InstallmentSchedule{
						{
							DueDate:         dueDate,
							State:           valueobject.ScheduleStatePending,
							DuePrincipalAmt: "100.00",
						},
					}
				}

				account.LateDetection(schedules, now)

				if account.DaysPastDue != tt.daysPastDue {
					t.Errorf("expected DaysPastDue %d, got %d", tt.daysPastDue, account.DaysPastDue)
				}
				if account.State != tt.expectedState {
					t.Errorf("expected State %s, got %s", tt.expectedState, account.State)
				}
			})
		}
	})

	t.Run("Default Threshold transition", func(t *testing.T) {
		// DPD = 90 (equal to 90 threshold) -> should NOT transition to DEFAULT (since it needs DPD > threshold)
		account90 := &CreditAccount{
			State:                  valueobject.AccountStateActive,
			ArrearsTolerancePeriod: 5,
			DefaultDPDThreshold:    90,
		}
		dueDate90 := now.AddDate(0, 0, -90)
		schedules90 := []entity.InstallmentSchedule{
			{
				DueDate:         dueDate90,
				State:           valueobject.ScheduleStatePending,
				DuePrincipalAmt: "100.00",
			},
		}
		account90.LateDetection(schedules90, now)
		isDefault90 := account90.CheckForDefault(now)
		if isDefault90 {
			t.Error("CheckForDefault should return false at DPD = 90")
		}
		if account90.State != valueobject.AccountStateInArrears {
			t.Errorf("expected state to remain IN_ARREARS at DPD = 90, got %s", account90.State)
		}

		// DPD = 91 (greater than 90 threshold) -> should transition to DEFAULT
		account91 := &CreditAccount{
			State:                  valueobject.AccountStateActive,
			ArrearsTolerancePeriod: 5,
			DefaultDPDThreshold:    90,
		}
		dueDate91 := now.AddDate(0, 0, -91)
		schedules91 := []entity.InstallmentSchedule{
			{
				DueDate:         dueDate91,
				State:           valueobject.ScheduleStatePending,
				DuePrincipalAmt: "100.00",
			},
		}
		account91.LateDetection(schedules91, now)
		isDefault91 := account91.CheckForDefault(now)
		if !isDefault91 {
			t.Error("CheckForDefault should return true at DPD = 91")
		}
		if account91.State != valueobject.AccountStateDefault {
			t.Errorf("expected state to transition to DEFAULT at DPD = 91, got %s", account91.State)
		}
	})

	t.Run("LastSetToArrearsDate Lifecycle & Idempotency", func(t *testing.T) {
		account := &CreditAccount{
			State:                  valueobject.AccountStateActive,
			ArrearsTolerancePeriod: 5,
			DefaultDPDThreshold:    90,
		}

		// 1. DPD = 6 (over tolerance) -> transition to IN_ARREARS, timestamp set
		t1 := now
		schedules := []entity.InstallmentSchedule{
			{
				DueDate:         t1.AddDate(0, 0, -6),
				State:           valueobject.ScheduleStatePending,
				DuePrincipalAmt: "100.00",
			},
		}
		account.LateDetection(schedules, t1)

		if account.State != valueobject.AccountStateInArrears {
			t.Fatalf("expected state IN_ARREARS, got %s", account.State)
		}
		if account.LastSetToArrearsDate == nil {
			t.Fatalf("expected LastSetToArrearsDate to be set")
		}
		savedArrearsDate := *account.LastSetToArrearsDate

		// 2. DPD = 7 (remains IN_ARREARS) -> timestamp unchanged (idempotency check)
		t2 := t1.AddDate(0, 0, 1)
		schedules = []entity.InstallmentSchedule{
			{
				DueDate:         t1.AddDate(0, 0, -6), // still due since t1.AddDate(0,0,-6)
				State:           valueobject.ScheduleStatePending,
				DuePrincipalAmt: "100.00",
			},
		}
		account.LateDetection(schedules, t2)

		if account.State != valueobject.AccountStateInArrears {
			t.Fatalf("expected state to remain IN_ARREARS, got %s", account.State)
		}
		if !account.LastSetToArrearsDate.Equal(savedArrearsDate) {
			t.Errorf("LastSetToArrearsDate should be idempotent; changed from %v to %v", savedArrearsDate, *account.LastSetToArrearsDate)
		}

		// 3. DPD = 3 (within tolerance) -> transition back to ACTIVE, timestamp nil
		schedules = []entity.InstallmentSchedule{
			{
				DueDate:         t2.AddDate(0, 0, -3),
				State:           valueobject.ScheduleStatePending,
				DuePrincipalAmt: "100.00",
			},
		}
		account.LateDetection(schedules, t2)

		if account.State != valueobject.AccountStateActive {
			t.Fatalf("expected state to return to ACTIVE, got %s", account.State)
		}
		if account.LastSetToArrearsDate != nil {
			t.Errorf("expected LastSetToArrearsDate to be nil, got %v", *account.LastSetToArrearsDate)
		}

		// 4. DPD = 6 again -> transitions to IN_ARREARS, timestamp updated to t3
		t3 := t2.AddDate(0, 0, 5)
		schedules = []entity.InstallmentSchedule{
			{
				DueDate:         t3.AddDate(0, 0, -6),
				State:           valueobject.ScheduleStatePending,
				DuePrincipalAmt: "100.00",
			},
		}
		account.LateDetection(schedules, t3)

		if account.State != valueobject.AccountStateInArrears {
			t.Fatalf("expected state to transition to IN_ARREARS again, got %s", account.State)
		}
		if account.LastSetToArrearsDate == nil {
			t.Fatalf("expected LastSetToArrearsDate to be set again")
		}
		if account.LastSetToArrearsDate.Equal(savedArrearsDate) {
			t.Errorf("LastSetToArrearsDate should be updated to t3, got stale value t1")
		}
	})

	t.Run("Multi-schedule max DPD tracking", func(t *testing.T) {
		account := &CreditAccount{
			State:                  valueobject.AccountStateActive,
			ArrearsTolerancePeriod: 5,
			DefaultDPDThreshold:    90,
		}

		schedules := []entity.InstallmentSchedule{
			{
				DueDate:         now.AddDate(0, 0, 0), // DPD = 0
				State:           valueobject.ScheduleStatePending,
				DuePrincipalAmt: "100.00",
			},
			{
				DueDate:         now.AddDate(0, 0, -3), // DPD = 3
				State:           valueobject.ScheduleStatePending,
				DuePrincipalAmt: "100.00",
			},
			{
				DueDate:         now.AddDate(0, 0, -8), // DPD = 8
				State:           valueobject.ScheduleStatePending,
				DuePrincipalAmt: "100.00",
			},
		}

		account.LateDetection(schedules, now)

		if account.DaysPastDue != 8 {
			t.Errorf("expected max DaysPastDue to be 8, got %d", account.DaysPastDue)
		}
		if account.State != valueobject.AccountStateInArrears {
			t.Errorf("expected State IN_ARREARS (8 > 5), got %s", account.State)
		}
	})
}

func TestLateDetection_BillingStatements(t *testing.T) {
	now := time.Now()

	t.Run("Multi-statement max DPD tracking & transitions", func(t *testing.T) {
		account := &CreditAccount{
			State:                  valueobject.AccountStateActive,
			ArrearsTolerancePeriod: 5,
			DefaultDPDThreshold:    90,
		}

		statements := []entity.BillingStatement{
			{
				DueDate:         now.AddDate(0, 0, 0), // DPD = 0
				State:           valueobject.StatementStateIssued,
				DuePrincipalAmt: "100.00",
			},
			{
				DueDate:         now.AddDate(0, 0, -6), // DPD = 6
				State:           valueobject.StatementStateIssued,
				DuePrincipalAmt: "100.00",
			},
			{
				DueDate:         now.AddDate(0, 0, -2), // DPD = 2
				State:           valueobject.StatementStateIssued,
				DuePrincipalAmt: "100.00",
			},
		}

		account.LateDetectionStatement(statements, now)

		if account.DaysPastDue != 6 {
			t.Errorf("expected max DaysPastDue to be 6, got %d", account.DaysPastDue)
		}
		if account.State != valueobject.AccountStateInArrears {
			t.Errorf("expected State IN_ARREARS (6 > 5), got %s", account.State)
		}
		if account.LastSetToArrearsDate == nil {
			t.Errorf("expected LastSetToArrearsDate to be set")
		}
	})
}

func TestLateDetection_UpdatedAt(t *testing.T) {
	now := time.Now()

	t.Run("UpdatedAt is updated when DPD changes but state remains same", func(t *testing.T) {
		initialTime := now.Add(-10 * time.Hour)
		account := &CreditAccount{
			State:                  valueobject.AccountStateActive,
			ArrearsTolerancePeriod: 5,
			DefaultDPDThreshold:    90,
			UpdatedAt:              initialTime,
		}

		// Day 1: DPD = 6 (over tolerance) -> transitions to IN_ARREARS, UpdatedAt must change
		t1 := now
		schedules := []entity.InstallmentSchedule{
			{
				DueDate:         t1.AddDate(0, 0, -6),
				State:           valueobject.ScheduleStatePending,
				DuePrincipalAmt: "100.00",
			},
		}

		account.LateDetection(schedules, t1)

		if account.State != valueobject.AccountStateInArrears {
			t.Fatalf("expected state IN_ARREARS")
		}
		if account.UpdatedAt.Equal(initialTime) {
			t.Errorf("expected UpdatedAt to change from initialTime on state transition")
		}

		// Save current UpdatedAt
		updatedTime1 := account.UpdatedAt

		// Day 2: DPD = 7 (state remains IN_ARREARS) -> DPD changes, UpdatedAt must change to t2
		t2 := t1.AddDate(0, 0, 1)
		schedules = []entity.InstallmentSchedule{
			{
				DueDate:         t1.AddDate(0, 0, -6),
				State:           valueobject.ScheduleStatePending,
				DuePrincipalAmt: "100.00",
			},
		}

		account.LateDetection(schedules, t2)

		if account.State != valueobject.AccountStateInArrears {
			t.Fatalf("expected state to remain IN_ARREARS")
		}
		if account.UpdatedAt.Equal(updatedTime1) {
			t.Errorf("expected UpdatedAt to change when DPD changes from 6 to 7")
		}

		// Save current UpdatedAt again
		updatedTime2 := account.UpdatedAt

		// Day 3: Run LateDetection again with same DPD = 7 -> no changes, UpdatedAt must remain unchanged
		account.LateDetection(schedules, t2)

		if !account.UpdatedAt.Equal(updatedTime2) {
			t.Errorf("expected UpdatedAt to remain unchanged when there are no changes, got %v", account.UpdatedAt)
		}
	})
}

func TestCreditAccount_RestructureLimit(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name             string
		maxRestructure   int
		restructureCount int
		wantErr          bool
		expectedCount    int
	}{
		{"Limit=0, Count=0 -> Error", 0, 0, true, 0},
		{"Limit=1, Count=0 -> Success", 1, 0, false, 1},
		{"Limit=1, Count=1 -> Error", 1, 1, true, 1},
		{"Limit=3, Count=2 -> Success", 3, 2, false, 3},
		{"Limit=3, Count=3 -> Error", 3, 3, true, 3},
		{"Limit=3, Count=4 -> Error", 3, 4, true, 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account := &CreditAccount{
				State:               valueobject.AccountStateActive,
				MaxRestructureCount: tt.maxRestructure,
				RestructureCount:    tt.restructureCount,
				EodBalancePrincipal: "1000.0000",
				RepaymentPeriodUnit: "MONTH",
			}

			schedules := []entity.InstallmentSchedule{
				{
					InstallmentNumber: 1,
					State:             valueobject.ScheduleStatePending,
				},
			}

			newSchedules, err := account.Restructure(schedules, now, "0.1000", 2, "")
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error, got nil")
				} else if !errors.Is(err, ErrMaxRestructureExceeded) {
					t.Errorf("expected ErrMaxRestructureExceeded, got %v", err)
				}
				if account.RestructureCount != tt.restructureCount {
					t.Errorf("expected RestructureCount to remain %d, got %d", tt.restructureCount, account.RestructureCount)
				}
			} else {
				if err != nil {
					t.Errorf("expected no error, got %v", err)
				}
				if account.RestructureCount != tt.expectedCount {
					t.Errorf("expected RestructureCount %d, got %d", tt.expectedCount, account.RestructureCount)
				}
				if len(newSchedules) != 2 {
					t.Errorf("expected 2 new schedules, got %d", len(newSchedules))
				}
			}
		})
	}
}

func TestGenerateSchedules_Dates(t *testing.T) {
	account := &CreditAccount{
		ID:                            "acc_test",
		CompanyID:                     "company_test",
		State:                         valueobject.AccountStateActive,
		RepaymentStructure:            "INSTALLMENT_BASED",
		OriginalPrincipal:             "1000.0000",
		RepaymentNumberOfInstallments: 3,
		InterestRate:                  "0.1200",
		InterestType:                  "DECLINING_BALANCE",
		RepaymentPeriodUnit:           "MONTH",
		DaysInYear:                    "360",
	}

	startDate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	schedules := account.GenerateSchedules(startDate)

	if len(schedules) != 3 {
		t.Fatalf("expected 3 schedules, got %d", len(schedules))
	}

	// Verify that due dates are sequential and 1 month apart (Option B)
	// Snapped to 23:59:59.000 of the due day
	expectedDates := []time.Time{
		time.Date(2025, 2, 1, 23, 59, 59, 0, time.UTC),
		time.Date(2025, 3, 1, 23, 59, 59, 0, time.UTC),
		time.Date(2025, 4, 1, 23, 59, 59, 0, time.UTC),
	}

	for i, s := range schedules {
		if !s.DueDate.Equal(expectedDates[i]) {
			t.Errorf("schedule %d: expected DueDate %s, got %s", i+1, expectedDates[i].Format(time.RFC3339), s.DueDate.Format(time.RFC3339))
		}
	}
}

func TestFrozenStateSemantics(t *testing.T) {
	now := time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC)

	// Create frozen account
	account := &CreditAccount{
		ID:                     "acc_frozen",
		CompanyID:              "company_1",
		State:                  valueobject.AccountStateFrozen,
		InterestRate:           "0.1200",
		InterestType:           "DECLINING_BALANCE",
		PenaltyRate:            "0.0500",
		EodBalancePrincipal:    "1000.0000",
		OriginalPrincipal:      "1000.0000",
		DaysInYear:             "360",
		DefaultDPDThreshold:    90,
		ArrearsTolerancePeriod: 0,
		DaysPastDue:            0,
		DaysInArrears:          0,
	}

	// Create some overdue schedules
	schedules := []entity.InstallmentSchedule{
		{
			InstallmentNumber:    1,
			DueDate:              now.Add(-10 * 24 * time.Hour), // 10 days overdue
			State:                valueobject.ScheduleStatePending,
			ExpectedPrincipalAmt: "500.0000",
			ExpectedInterestAmt:  "10.0000",
			DuePrincipalAmt:      "500.0000",
			DueInterestAmt:       "10.0000",
		},
	}

	// 1. Verify DPD continues calculating and updating in LateDetection
	account.LateDetection(schedules, now)
	if account.DaysPastDue != 10 {
		t.Errorf("expected DaysPastDue to be 10, got %d", account.DaysPastDue)
	}
	if account.DaysInArrears != 10 {
		t.Errorf("expected DaysInArrears to be 10, got %d", account.DaysInArrears)
	}
	// The state must remain FROZEN
	if account.State != valueobject.AccountStateFrozen {
		t.Errorf("expected state to remain FROZEN, got %s", account.State)
	}

	// 2. Verify interest/penalty accruals are skipped for frozen account
	interestTxns := account.RecognizeEarnedInterest(schedules, n(0), now, "EOD Interest Accrual")
	if len(interestTxns) != 0 {
		t.Errorf("expected no interest transactions for frozen account, got %d", len(interestTxns))
	}
	penaltyTxns := account.AccruePenalty(schedules, now, "SYSTEM", "EOD Penalty Accrual")
	if len(penaltyTxns) != 0 {
		t.Errorf("expected no penalty transactions for frozen account, got %d", len(penaltyTxns))
	}

	// 3. Verify automatic write-off is skipped (CheckForWriteOff returns false)
	// even if DPD exceeds threshold + 180 (90 + 180 = 270)
	account.DaysPastDue = 300
	account.DaysInArrears = 300
	if _, ok := account.CheckForWriteOff(schedules, nil, n(0), now); ok {
		t.Error("expected CheckForWriteOff to return false for frozen account")
	}
	if account.State != valueobject.AccountStateFrozen {
		t.Errorf("expected state to remain FROZEN after CheckForWriteOff, got %s", account.State)
	}

	// 4. Verify manual WriteOff fails on frozen account
	_, err := account.WriteOff(schedules, nil, n(0), now)
	if err == nil {
		t.Error("expected manual WriteOff to fail on frozen account, but it succeeded")
	}

	// 5. Verify manual WriteOff fails on active/in arrears accounts
	activeAccount := &CreditAccount{State: valueobject.AccountStateActive}
	if _, err := activeAccount.WriteOff(nil, nil, n(0), now); err == nil {
		t.Error("expected manual WriteOff to fail on active account")
	}
	arrearsAccount := &CreditAccount{State: valueobject.AccountStateInArrears}
	if _, err := arrearsAccount.WriteOff(nil, nil, n(0), now); err == nil {
		t.Error("expected manual WriteOff to fail on in arrears account")
	}

	// 6. Verify manual WriteOff succeeds on DEFAULT account
	defaultAccount := &CreditAccount{State: valueobject.AccountStateDefault}
	if _, err := defaultAccount.WriteOff(nil, nil, n(0), now); err != nil {
		t.Errorf("expected manual WriteOff to succeed on default account, got err: %v", err)
	}
	if defaultAccount.State != valueobject.AccountStateWriteOff {
		t.Errorf("expected state to transition to WRITE_OFF, got %s", defaultAccount.State)
	}

	// 7. Verify Unfreeze recalculates state correctly
	account.DaysPastDue = 100 // > DefaultDPDThreshold (90)
	if err := account.Unfreeze(now); err != nil {
		t.Errorf("expected Unfreeze to succeed, got error: %v", err)
	}
	if account.State != valueobject.AccountStateDefault {
		t.Errorf("expected unrozen account state to recalculate to DEFAULT, got %s", account.State)
	}
}
