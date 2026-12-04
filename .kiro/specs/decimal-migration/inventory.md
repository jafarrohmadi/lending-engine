# Float inventory (decimal-migration 1.5)

Generated 2026-12-04 by `go test ./internal/pkg/core-engine/guard/ -run TestFloatGuard -args -list-uses`: 529 uses in 104 functions under domain/, usecase/ and repository/ (excluding tests and mocks). Controllers and the analysis package are outside the guard and listed in task 7.

| File | Function | Uses |
|---|---|---|
| domain/aggregate/account.go | CreditAccount.AccrueInterestStatement | 9 |
| domain/aggregate/account.go | CreditAccount.AccruePenalty | 5 |
| domain/aggregate/account.go | CreditAccount.AccruePenaltyStatement | 9 |
| domain/aggregate/account.go | CreditAccount.ApplyOverpayment | 2 |
| domain/aggregate/account.go | CreditAccount.AuthorizeDrawdown | 6 |
| domain/aggregate/account.go | CreditAccount.CheckForWriteOff | 1 |
| domain/aggregate/account.go | CreditAccount.ExecuteEarlySettlement | 6 |
| domain/aggregate/account.go | CreditAccount.GenerateBillingStatement | 8 |
| domain/aggregate/account.go | CreditAccount.GenerateEarlySettlementQuote | 1 |
| domain/aggregate/account.go | CreditAccount.GenerateSchedules | 2 |
| domain/aggregate/account.go | CreditAccount.ProcessInstallmentPayment | 9 |
| domain/aggregate/account.go | CreditAccount.ProcessOverpayment | 5 |
| domain/aggregate/account.go | CreditAccount.ProcessStatementPayment | 23 |
| domain/aggregate/account.go | CreditAccount.RecognizeEarnedInterest | 2 |
| domain/aggregate/account.go | CreditAccount.RecordAllocation | 17 |
| domain/aggregate/account.go | CreditAccount.Restructure | 13 |
| domain/aggregate/account.go | CreditAccount.ReverseInstallmentPayment | 8 |
| domain/aggregate/account.go | CreditAccount.ReverseStatementPayment | 8 |
| domain/aggregate/account.go | CreditAccount.SettleDrawdown | 9 |
| domain/aggregate/account.go | CreditAccount.UnwindAllocation | 17 |
| domain/aggregate/account.go | CreditAccount.UpdateDueAmounts | 18 |
| domain/aggregate/account.go | CreditAccount.UpdateDueAmountsStatement | 18 |
| domain/aggregate/account.go | CreditAccount.UpdateEodBalance | 3 |
| domain/aggregate/account.go | CreditAccount.ValidateManualTransaction | 1 |
| domain/aggregate/account.go | CreditAccount.WriteOff | 1 |
| domain/aggregate/account.go | CreditAccount.earlySettlementTerms | 1 |
| domain/aggregate/account.go | CreditAccount.recalculateAccountState | 5 |
| domain/aggregate/account.go | CreditAccount.reducePrincipalBalance | 3 |
| domain/aggregate/account.go | CreditAccount.writeOffOutstanding | 3 |
| domain/aggregate/account.go | earnedInterest | 2 |
| domain/aggregate/account.go | parseMoney | 2 |
| domain/aggregate/account.go | roundMoney | 2 |
| domain/aggregate/account.go | settlementTerms.total | 1 |
| domain/aggregate/account.go | type settlementTerms | 3 |
| domain/aggregate/account.go | validateRestructureTerms | 2 |
| domain/aggregate/funding_source.go | FundingSource.DecrementUtilization | 3 |
| domain/aggregate/funding_source.go | FundingSource.HasAvailableCapacity | 3 |
| domain/aggregate/funding_source.go | FundingSource.IncrementUtilization | 3 |
| domain/entity/billing_statement.go | BillingStatement.UnwindAllocation | 23 |
| domain/entity/funding_allocation.go | FundingAllocation.DecrementAllocatedAmount | 3 |
| domain/entity/funding_allocation.go | FundingAllocation.IncrementAllocatedAmount | 3 |
| domain/entity/installment_schedule.go | InstallmentSchedule.AccruePenalty | 5 |
| domain/entity/installment_schedule.go | InstallmentSchedule.AccruePenaltyCapped | 6 |
| domain/entity/installment_schedule.go | InstallmentSchedule.IsFullyPaid | 4 |
| domain/entity/installment_schedule.go | InstallmentSchedule.RecordAllocation | 17 |
| domain/entity/installment_schedule.go | InstallmentSchedule.UnwindAllocation | 17 |
| domain/event/drawdown_authorized.go | NewDrawdownAuthorized | 1 |
| domain/event/drawdown_authorized.go | type DrawdownAuthorized | 1 |
| domain/event/drawdown_settled.go | NewDrawdownSettled | 1 |
| domain/event/drawdown_settled.go | type DrawdownSettled | 1 |
| domain/service/cap_policy.go | CapPolicyConfig.ApplyCap | 2 |
| domain/service/cap_policy.go | CapPolicyConfig.CapHeadroom | 1 |
| domain/service/cap_policy.go | parseDecimalCap | 2 |
| domain/service/cap_policy.go | type CapPolicyConfig | 3 |
| domain/service/funding_allocator.go | DistributeAmount | 7 |
| domain/service/funding_allocator.go | RoundDecimal | 3 |
| domain/service/interest_calculator.go | ComputeDailyInterest | 3 |
| domain/service/interest_calculator.go | ComputePenaltyForPrincipal | 2 |
| domain/service/interest_calculator.go | EarnedScheduleInterest | 2 |
| domain/service/interest_calculator.go | type DailyInterestResult | 2 |
| domain/service/payment_allocator.go | AllocateComponents | 3 |
| domain/service/payment_allocator.go | ComponentAllocation.Total | 1 |
| domain/service/payment_allocator.go | type ComponentAllocation | 5 |
| domain/service/payment_allocator.go | type DueAmounts | 4 |
| domain/service/schedule_generator.go | GenerateSchedules | 2 |
| domain/service/schedule_generator.go | ResolveDaysInYear | 2 |
| domain/service/schedule_generator.go | SolveMaxPrincipal | 5 |
| domain/service/schedule_generator.go | SolveMaxRateIncrease | 9 |
| domain/service/schedule_generator.go | SolveMaxTenor | 1 |
| domain/service/schedule_generator.go | buildScheduleSlice | 3 |
| domain/service/schedule_generator.go | decliningBalanceAmortization | 8 |
| domain/service/schedule_generator.go | decliningBalanceTieredAmortization | 11 |
| domain/service/schedule_generator.go | flatAmortization | 8 |
| domain/service/schedule_generator.go | periodRate | 3 |
| domain/service/schedule_generator.go | type ScheduleParams | 2 |
| usecase/compare_tenors_usecase.go | CompareTenors | 8 |
| usecase/compare_tenors_usecase.go | type CompareTenorsRequest | 4 |
| usecase/compare_tenors_usecase.go | type TenorComparisonItem | 6 |
| usecase/disburse_loan_usecase.go | disburseLoanUsecaseImpl.Execute | 1 |
| usecase/drawdown_usecase.go | drawdownUsecaseImpl.Authorize | 1 |
| usecase/drawdown_usecase.go | drawdownUsecaseImpl.Settle | 2 |
| usecase/drawdown_usecase.go | type DrawdownUsecase | 2 |
| usecase/early_settlement_usecase.go | earlySettlementUsecaseImpl.Execute | 9 |
| usecase/early_settlement_usecase.go | earlySettlementUsecaseImpl.GetQuote | 6 |
| usecase/funding_service.go | WireDisbursementFunding | 10 |
| usecase/funding_service.go | WireRepaymentFunding | 5 |
| usecase/funding_service.go | WireReversalFunding | 3 |
| usecase/interest_ledger.go | RecognizedInterest | 2 |
| usecase/public_calculation_usecase.go | publicCalculationUsecaseImpl.Execute | 3 |
| usecase/public_calculation_usecase.go | validateRateSchedule | 1 |
| usecase/record_payment_usecase.go | recordPaymentUsecaseImpl.Execute | 8 |
| usecase/reverse_payment_usecase.go | reversePaymentUsecaseImpl.Execute | 5 |
| usecase/simulate_extra_payment_usecase.go | SimulateExtraPayment | 7 |
| usecase/simulate_extra_payment_usecase.go | annualToPeriodRate | 2 |
| usecase/simulate_extra_payment_usecase.go | simComputePMT | 6 |
| usecase/simulate_extra_payment_usecase.go | simReduceInstallment | 4 |
| usecase/simulate_extra_payment_usecase.go | simReduceTenor | 5 |
| usecase/simulate_extra_payment_usecase.go | simRound | 3 |
| usecase/simulate_extra_payment_usecase.go | type ExtraPaymentEvent | 3 |
| usecase/simulate_extra_payment_usecase.go | type ExtraPaymentItem | 1 |
| usecase/simulate_extra_payment_usecase.go | type LoanSummary | 3 |
| usecase/simulate_extra_payment_usecase.go | type SimScheduleRow | 6 |
| usecase/simulate_extra_payment_usecase.go | type SimulateExtraPaymentRequest | 2 |
| usecase/simulate_extra_payment_usecase.go | type SimulatedLoanSummary | 1 |
