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
func WireDisbursementFunding(ctx context.Context, uow repository.UnitOfWork, account *aggregate.CreditAccount, amount float64) error {
	if amount <= 0 {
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
	limits := make([]float64, len(sources))
	totalLimit := 0.0
	for i, s := range sources {
		lim := decimal.ParseDecimal(s.TotalFacilityLimit)
		limits[i] = lim
		totalLimit += lim
	}

	if totalLimit == 0 {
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

	for i, s := range sources {
		allocPct := limits[i] / totalLimit
		allocAmt := allocatedAmounts[i]

		if existing, ok := allocMap[s.ID]; ok {
			// Update existing allocation
			currAllocAmt := decimal.ParseDecimal(existing.AllocatedAmount)
			newAllocAmt := currAllocAmt + allocAmt
			existing.AllocatedAmount = decimal.FormatDecimal(newAllocAmt)
			existing.UpdatedAt = time.Now()

			// Recalculate allocation percentage
			// Wait, let's keep the percentage or update it based on the new total across all allocations
			// Let's compute the new total allocated amount for the account
			totalAllocAmt := 0.0
			for j, src := range sources {
				currShare := 0.0
				if extAlloc, ok2 := allocMap[src.ID]; ok2 {
					currShare = decimal.ParseDecimal(extAlloc.AllocatedAmount)
				}
				if j == i {
					currShare += allocAmt
				} else {
					// Add the new share if it is not yet updated
					currShare += allocatedAmounts[j]
				}
				totalAllocAmt += currShare
			}
			if totalAllocAmt > 0 {
				existing.AllocationPercentage = decimal.FormatDecimal((currAllocAmt + allocAmt) / totalAllocAmt)
			} else {
				existing.AllocationPercentage = decimal.FormatDecimal(allocPct)
			}

			if err := uow.FundingRepo().UpdateAllocation(ctx, existing); err != nil {
				return fmt.Errorf("failed to update funding allocation: %w", err)
			}
		} else {
			// Create FundingAllocation record
			alloc := &entity.FundingAllocation{
				ID:                   ulid.Make().String(),
				CompanyID:            account.CompanyID,
				AccountID:            account.ID,
				FundingSourceID:      s.ID,
				AllocationPercentage: decimal.FormatDecimal(allocPct),
				AllocatedAmount:      decimal.FormatDecimal(allocAmt),
				Status:               valueobject.AllocationStatusActive,
				CreatedAt:            time.Now(),
				UpdatedAt:            time.Now(),
			}

			if err := uow.FundingRepo().CreateAllocation(ctx, alloc); err != nil {
				return fmt.Errorf("failed to create funding allocation: %w", err)
			}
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
func WireRepaymentFunding(ctx context.Context, uow repository.UnitOfWork, account *aggregate.CreditAccount, principalAmount float64) error {
	if principalAmount <= 0 {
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
	totalAllocated := 0.0
	for _, a := range allocs {
		totalAllocated += decimal.ParseDecimal(a.AllocatedAmount)
	}

	// 3. Determine the weights and distribute the principal repayment amount
	weights := make([]float64, len(allocs))
	for i, a := range allocs {
		if totalAllocated > 0 {
			weights[i] = decimal.ParseDecimal(a.AllocatedAmount)
		} else {
			weights[i] = decimal.ParseDecimal(a.AllocationPercentage)
		}
	}

	repayAmounts := service.DistributeAmount(principalAmount, weights)

	// 4. Update each allocation and its funding source
	for i, a := range allocs {
		repayAmt := repayAmounts[i]
		if repayAmt == 0 {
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
func WireReversalFunding(ctx context.Context, uow repository.UnitOfWork, account *aggregate.CreditAccount, principalReversed float64) error {
	if principalReversed <= 0 {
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
	weights := make([]float64, len(allocs))
	for i, a := range allocs {
		weights[i] = decimal.ParseDecimal(a.AllocationPercentage)
	}

	revAmounts := service.DistributeAmount(principalReversed, weights)

	// 3. Update each allocation and its funding source
	for i, a := range allocs {
		revAmt := revAmounts[i]
		if revAmt == 0 {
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
