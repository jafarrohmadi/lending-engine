package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/crediq/core/pkg/util/decimal"
	"github.com/oklog/ulid/v2"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/service"
)

// DistributeAmount and RoundDecimal have been promoted to the domain layer.
// See: internal/pkg/core-engine/model/aggregate/funding_allocator.go

// WireDisbursementFunding splits disbursement amount proportionally across active funding sources
func WireDisbursementFunding(ctx context.Context, uow repository.UnitOfWork, account *aggregate.CreditAccount, amount decimal.Money) error {
	if !amount.IsPositive() {
		return nil
	}

	// 1. Fetch funding sources for this company and currency
	sources, err := uow.FundingRepo().ListSourcesByCompanyAndCurrency(ctx, account.CompanyID, account.CurrencyCode)
	if err != nil {
		return fmt.Errorf("failed to list funding sources: %w", err)
	}
	if len(sources) == 0 {
		return aggregate.ErrNoFundingSourceRegistered
	}

	// 2. Extract limits and calculate total limit
	limits := make([]decimal.Money, len(sources))
	for i, s := range sources {
		limits[i] = decimal.ParseOrZero(s.TotalFacilityLimit)
	}
	totalLimit := decimal.Sum(limits...)

	if totalLimit.IsZero() {
		return fmt.Errorf("total facility limit of registered funding sources is zero")
	}

	// 3. Distribute the disbursement amount proportionally
	allocatedAmounts := service.DistributeAmount(amount, limits)

	// 4. Save allocations and update sources
	// First, fetch existing active allocations for the account
	existingAllocs, err := uow.FundingRepo().ListAllocationsByAccountID(ctx, account.ID)
	if err != nil {
		return fmt.Errorf("failed to list existing allocations: %w", err)
	}

	allocMap := make(map[string]*entity.FundingAllocation)
	for i := range existingAllocs {
		allocMap[existingAllocs[i].FundingSourceID] = &existingAllocs[i]
	}

	// Total allocated to the account once this disbursement is added: what was allocated before
	// plus the new parts. (The old code re-read allocations it had already updated in this loop
	// and counted their new part twice.)
	totalAfter := decimal.Sum(allocatedAmounts...)
	for i := range existingAllocs {
		totalAfter = totalAfter.Add(decimal.ParseOrZero(existingAllocs[i].AllocatedAmount))
	}

	for i, s := range sources {
		allocPct := decimal.Div(limits[i], totalLimit)
		allocAmt := allocatedAmounts[i]

		if existing, ok := allocMap[s.ID]; ok {
			// Update existing allocation
			currAllocAmt := decimal.ParseOrZero(existing.AllocatedAmount)
			newAllocAmt := currAllocAmt.Add(allocAmt)
			existing.AllocatedAmount = decimal.Format(newAllocAmt)
			existing.UpdatedAt = time.Now()

			// This source's share of the account's total allocation after this disbursement.
			totalAllocAmt := totalAfter
			if totalAllocAmt.IsPositive() {
				existing.AllocationPercentage = decimal.Format(decimal.Div(newAllocAmt, totalAllocAmt))
			} else {
				existing.AllocationPercentage = decimal.Format(allocPct)
			}

			if err := uow.FundingRepo().UpdateAllocation(ctx, existing); err != nil {
				return fmt.Errorf("failed to update funding allocation: %w", err)
			}
		} else {
			newAllocPct := allocPct
			if totalAfter.IsPositive() {
				newAllocPct = decimal.Div(allocAmt, totalAfter)
			}
			// Create FundingAllocation record
			alloc := &entity.FundingAllocation{
				ID:                   ulid.Make().String(),
				CompanyID:            account.CompanyID,
				AccountID:            account.ID,
				FundingSourceID:      s.ID,
				AllocationPercentage: decimal.Format(newAllocPct),
				AllocatedAmount:      decimal.Format(allocAmt),
				Status:               valueobject.AllocationStatusActive,
				CreatedAt:            time.Now(),
				UpdatedAt:            time.Now(),
			}

			if err := uow.FundingRepo().CreateAllocation(ctx, alloc); err != nil {
				return fmt.Errorf("failed to create funding allocation: %w", err)
			}
		}

		if !s.HasAvailableCapacity(allocAmt) {
			return fmt.Errorf("funding source %s has insufficient available capacity for %s", s.ID, decimal.Format(allocAmt))
		}

		// Increment utilized_facility
		s.IncrementUtilization(allocAmt)
		s.UpdatedAt = time.Now()

		if err := uow.FundingRepo().UpdateSource(ctx, &s); err != nil {
			return fmt.Errorf("failed to update funding source utilized facility: %w", err)
		}
	}
	return nil
}

// WireRepaymentFunding splits repayment principal amount proportionally across allocations
func WireRepaymentFunding(ctx context.Context, uow repository.UnitOfWork, account *aggregate.CreditAccount, principalAmount decimal.Money) error {
	if !principalAmount.IsPositive() {
		return nil
	}

	// 1. Fetch existing allocations for the account
	allocs, err := uow.FundingRepo().ListAllocationsByAccountID(ctx, account.ID)
	if err != nil {
		return fmt.Errorf("failed to list funding allocations: %w", err)
	}
	if len(allocs) == 0 {
		return nil
	}

	// 2. Calculate total allocated amount to get the proportion of each allocation
	totalAllocated := decimal.Zero()
	for _, a := range allocs {
		totalAllocated = totalAllocated.Add(decimal.ParseOrZero(a.AllocatedAmount))
	}

	// 3. Determine the weights and distribute the principal repayment amount
	weights := make([]decimal.Money, len(allocs))
	for i, a := range allocs {
		if totalAllocated.IsPositive() {
			weights[i] = decimal.ParseOrZero(a.AllocatedAmount)
		} else {
			weights[i] = decimal.ParseOrZero(a.AllocationPercentage)
		}
	}

	repayAmounts := service.DistributeAmount(principalAmount, weights)

	// 4. Update each allocation and its funding source
	for i, a := range allocs {
		repayAmt := repayAmounts[i]
		if repayAmt.IsZero() {
			continue
		}

		// Decrement allocated_amount
		a.DecrementAllocatedAmount(repayAmt)
		a.UpdatedAt = time.Now()

		if err := uow.FundingRepo().UpdateAllocation(ctx, &a); err != nil {
			return fmt.Errorf("failed to update funding allocation: %w", err)
		}

		// Fetch the funding source to decrement utilized_facility
		source, err := uow.FundingRepo().GetSourceByID(ctx, a.FundingSourceID)
		if err != nil {
			return fmt.Errorf("failed to get funding source: %w", err)
		}

		// Decrement utilized_facility
		source.DecrementUtilization(repayAmt)
		source.UpdatedAt = time.Now()

		if err := uow.FundingRepo().UpdateSource(ctx, source); err != nil {
			return fmt.Errorf("failed to update funding source utilized facility: %w", err)
		}
	}

	return nil
}

// WireReversalFunding reverses the principal repayment split during payment reversals
func WireReversalFunding(ctx context.Context, uow repository.UnitOfWork, account *aggregate.CreditAccount, principalReversed decimal.Money) error {
	if !principalReversed.IsPositive() {
		return nil
	}

	// 1. Fetch allocations for the account
	allocs, err := uow.FundingRepo().ListAllocationsByAccountID(ctx, account.ID)
	if err != nil {
		return fmt.Errorf("failed to list funding allocations for reversal: %w", err)
	}
	if len(allocs) == 0 {
		return nil
	}

	// 2. We split the reversed principal proportionally based on their original allocation percentages
	weights := make([]decimal.Money, len(allocs))
	for i, a := range allocs {
		weights[i] = decimal.ParseOrZero(a.AllocationPercentage)
	}

	revAmounts := service.DistributeAmount(principalReversed, weights)

	// 3. Update each allocation and its funding source
	for i, a := range allocs {
		revAmt := revAmounts[i]
		if revAmt.IsZero() {
			continue
		}

		// Increment allocated_amount
		a.IncrementAllocatedAmount(revAmt)
		a.UpdatedAt = time.Now()

		if err := uow.FundingRepo().UpdateAllocation(ctx, &a); err != nil {
			return fmt.Errorf("failed to update funding allocation: %w", err)
		}

		// Fetch the funding source to increment utilized_facility
		source, err := uow.FundingRepo().GetSourceByID(ctx, a.FundingSourceID)
		if err != nil {
			return fmt.Errorf("failed to get funding source: %w", err)
		}

		// Increment utilized_facility
		source.IncrementUtilization(revAmt)
		source.UpdatedAt = time.Now()

		if err := uow.FundingRepo().UpdateSource(ctx, source); err != nil {
			return fmt.Errorf("failed to update funding source utilized facility: %w", err)
		}
	}

	return nil
}
