package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/crediq/core/pkg/util/decimal"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/service"
)

// FakeFundingRepository mocks repository.FundingRepository for testing
type FakeFundingRepository struct {
	repository.FundingRepository
	ListSourcesFunc     func(ctx context.Context, companyID string, currencyCode string) ([]aggregate.FundingSource, error)
	UpdateSourceFunc    func(ctx context.Context, source *aggregate.FundingSource) error
	CreateAllocFunc     func(ctx context.Context, allocation *entity.FundingAllocation) error
	ListAllocationsFunc func(ctx context.Context, accountID string) ([]entity.FundingAllocation, error)
	UpdateAllocFunc     func(ctx context.Context, allocation *entity.FundingAllocation) error
	GetSourceByIDFunc   func(ctx context.Context, id string) (*aggregate.FundingSource, error)
}

func (f *FakeFundingRepository) ListSourcesByCompanyAndCurrency(ctx context.Context, companyID string, currencyCode string) ([]aggregate.FundingSource, error) {
	if f.ListSourcesFunc != nil {
		return f.ListSourcesFunc(ctx, companyID, currencyCode)
	}
	return nil, nil
}

func (f *FakeFundingRepository) UpdateSource(ctx context.Context, source *aggregate.FundingSource) error {
	if f.UpdateSourceFunc != nil {
		return f.UpdateSourceFunc(ctx, source)
	}
	return nil
}

func (f *FakeFundingRepository) CreateAllocation(ctx context.Context, allocation *entity.FundingAllocation) error {
	if f.CreateAllocFunc != nil {
		return f.CreateAllocFunc(ctx, allocation)
	}
	return nil
}

func (f *FakeFundingRepository) ListAllocationsByAccountID(ctx context.Context, accountID string) ([]entity.FundingAllocation, error) {
	if f.ListAllocationsFunc != nil {
		return f.ListAllocationsFunc(ctx, accountID)
	}
	return nil, nil
}

func (f *FakeFundingRepository) UpdateAllocation(ctx context.Context, allocation *entity.FundingAllocation) error {
	if f.UpdateAllocFunc != nil {
		return f.UpdateAllocFunc(ctx, allocation)
	}
	return nil
}

func (f *FakeFundingRepository) GetSourceByID(ctx context.Context, id string) (*aggregate.FundingSource, error) {
	if f.GetSourceByIDFunc != nil {
		return f.GetSourceByIDFunc(ctx, id)
	}
	return nil, nil
}

// FakeUnitOfWork implements repository.UnitOfWork for funding service tests
type FakeUnitOfWork struct {
	repository.UnitOfWork
	fundingRepo *FakeFundingRepository
}

func (f *FakeUnitOfWork) FundingRepo() repository.FundingRepository {
	return f.fundingRepo
}

func TestDistributeAmount(t *testing.T) {
	tests := []struct {
		name        string
		totalAmount float64
		limits      []float64
		expected    []float64
	}{
		{
			name:        "Equal split",
			totalAmount: 1000,
			limits:      []float64{5000, 5000},
			expected:    []float64{500, 500},
		},
		{
			name:        "Proportional split",
			totalAmount: 1000,
			limits:      []float64{6000, 4000},
			expected:    []float64{600, 400},
		},
		{
			name:        "Rounding adjustment",
			totalAmount: 100,
			limits:      []float64{3000, 3000, 3000},
			expected:    []float64{33.3333, 33.3333, 33.3334}, // the last share takes the rounding remainder; the parts sum exactly
		},
		{
			name:        "Rounding adjustment with largest limit getting remainder",
			totalAmount: 100,
			limits:      []float64{2000, 5000, 3000},
			expected:    []float64{20.0000, 50.0000, 30.0000}, // No remainder adjustment needed here, but if so, largest limit gets it
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			limits := make([]decimal.Money, len(tt.limits))
			for i, l := range tt.limits {
				limits[i] = decimal.FromFloat(l)
			}
			res := service.DistributeAmount(decimal.FromFloat(tt.totalAmount), limits)
			for i, v := range res {
				if !v.Equal(decimal.FromFloat(tt.expected[i])) {
					t.Errorf("Expected share %d to be %f, got %s", i, tt.expected[i], v)
				}
			}
		})
	}
}

func TestWireDisbursementFunding_NoFundingSources(t *testing.T) {
	fakeRepo := &FakeFundingRepository{
		ListSourcesFunc: func(ctx context.Context, companyID string, currencyCode string) ([]aggregate.FundingSource, error) {
			return nil, nil
		},
	}
	fUow := &FakeUnitOfWork{fundingRepo: fakeRepo}
	account := &aggregate.CreditAccount{
		ID:           "acc-1",
		CompanyID:    "comp-1",
		CurrencyCode: "IDR",
	}

	err := WireDisbursementFunding(context.Background(), fUow, account, decimal.FromInt(1000))
	if !errors.Is(err, aggregate.ErrNoFundingSourceRegistered) {
		t.Errorf("Expected ErrNoFundingSourceRegistered, got: %v", err)
	}
}

func TestWireDisbursementFunding_Success(t *testing.T) {
	sources := []aggregate.FundingSource{
		{
			ID:                 "fs-1",
			CompanyID:          "comp-1",
			TotalFacilityLimit: "6000.0000",
			UtilizedFacility:   "1000.0000",
			CurrencyCode:       "IDR",
		},
		{
			ID:                 "fs-2",
			CompanyID:          "comp-1",
			TotalFacilityLimit: "4000.0000",
			UtilizedFacility:   "2000.0000",
			CurrencyCode:       "IDR",
		},
	}

	updatedSources := make(map[string]aggregate.FundingSource)
	createdAllocs := make([]entity.FundingAllocation, 0)

	fakeRepo := &FakeFundingRepository{
		ListSourcesFunc: func(ctx context.Context, companyID string, currencyCode string) ([]aggregate.FundingSource, error) {
			return sources, nil
		},
		UpdateSourceFunc: func(ctx context.Context, source *aggregate.FundingSource) error {
			updatedSources[source.ID] = *source
			return nil
		},
		CreateAllocFunc: func(ctx context.Context, allocation *entity.FundingAllocation) error {
			createdAllocs = append(createdAllocs, *allocation)
			return nil
		},
		ListAllocationsFunc: func(ctx context.Context, accountID string) ([]entity.FundingAllocation, error) {
			return nil, nil
		},
	}
	fUow := &FakeUnitOfWork{fundingRepo: fakeRepo}
	account := &aggregate.CreditAccount{
		ID:           "acc-1",
		CompanyID:    "comp-1",
		CurrencyCode: "IDR",
	}

	err := WireDisbursementFunding(context.Background(), fUow, account, decimal.FromInt(1000))
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Verify proportional splits (60/40 of 1000 => 600 and 400)
	if len(createdAllocs) != 2 {
		t.Errorf("Expected 2 allocations, got %d", len(createdAllocs))
	}
	for _, a := range createdAllocs {
		if a.FundingSourceID == "fs-1" {
			if !decimal.ParseOrZero(a.AllocatedAmount).Equal(decimal.MustParse("600")) {
				t.Errorf("Expected 600 allocated for fs-1, got %s", a.AllocatedAmount)
			}
		} else if a.FundingSourceID == "fs-2" {
			if !decimal.ParseOrZero(a.AllocatedAmount).Equal(decimal.MustParse("400")) {
				t.Errorf("Expected 400 allocated for fs-2, got %s", a.AllocatedAmount)
			}
		}
	}

	// Verify utilized facility increments
	if !decimal.ParseOrZero(updatedSources["fs-1"].UtilizedFacility).Equal(decimal.MustParse("1600")) {
		t.Errorf("Expected fs-1 utilized facility to be 1600, got %s", updatedSources["fs-1"].UtilizedFacility)
	}
	if !decimal.ParseOrZero(updatedSources["fs-2"].UtilizedFacility).Equal(decimal.MustParse("2400")) {
		t.Errorf("Expected fs-2 utilized facility to be 2400, got %s", updatedSources["fs-2"].UtilizedFacility)
	}
}

func TestWireRepaymentFunding(t *testing.T) {
	allocs := []entity.FundingAllocation{
		{
			ID:                   "alloc-1",
			FundingSourceID:      "fs-1",
			AccountID:            "acc-1",
			AllocationPercentage: "0.600000",
			AllocatedAmount:      "600.0000",
		},
		{
			ID:                   "alloc-2",
			FundingSourceID:      "fs-2",
			AccountID:            "acc-1",
			AllocationPercentage: "0.400000",
			AllocatedAmount:      "400.0000",
		},
	}

	sources := map[string]aggregate.FundingSource{
		"fs-1": {
			ID:               "fs-1",
			UtilizedFacility: "1600.0000",
		},
		"fs-2": {
			ID:               "fs-2",
			UtilizedFacility: "2400.0000",
		},
	}

	updatedAllocs := make(map[string]entity.FundingAllocation)
	updatedSources := make(map[string]aggregate.FundingSource)

	fakeRepo := &FakeFundingRepository{
		ListAllocationsFunc: func(ctx context.Context, accountID string) ([]entity.FundingAllocation, error) {
			return allocs, nil
		},
		UpdateAllocFunc: func(ctx context.Context, allocation *entity.FundingAllocation) error {
			updatedAllocs[allocation.ID] = *allocation
			return nil
		},
		GetSourceByIDFunc: func(ctx context.Context, id string) (*aggregate.FundingSource, error) {
			src := sources[id]
			return &src, nil
		},
		UpdateSourceFunc: func(ctx context.Context, source *aggregate.FundingSource) error {
			updatedSources[source.ID] = *source
			return nil
		},
	}
	fUow := &FakeUnitOfWork{fundingRepo: fakeRepo}
	account := &aggregate.CreditAccount{ID: "acc-1"}

	err := WireRepaymentFunding(context.Background(), fUow, account, decimal.FromInt(500))
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Verify repayment proportions (60/40 of 500 => 300 and 200)
	if !decimal.ParseOrZero(updatedAllocs["alloc-1"].AllocatedAmount).Equal(decimal.MustParse("300")) {
		t.Errorf("Expected alloc-1 allocated amount to be 300, got %s", updatedAllocs["alloc-1"].AllocatedAmount)
	}
	if !decimal.ParseOrZero(updatedAllocs["alloc-2"].AllocatedAmount).Equal(decimal.MustParse("200")) {
		t.Errorf("Expected alloc-2 allocated amount to be 200, got %s", updatedAllocs["alloc-2"].AllocatedAmount)
	}

	// Verify utilized facility decrements
	if !decimal.ParseOrZero(updatedSources["fs-1"].UtilizedFacility).Equal(decimal.MustParse("1300")) {
		t.Errorf("Expected fs-1 utilized facility to be 1300, got %s", updatedSources["fs-1"].UtilizedFacility)
	}
	if !decimal.ParseOrZero(updatedSources["fs-2"].UtilizedFacility).Equal(decimal.MustParse("2200")) {
		t.Errorf("Expected fs-2 utilized facility to be 2200, got %s", updatedSources["fs-2"].UtilizedFacility)
	}
}

func TestWireReversalFunding(t *testing.T) {
	allocs := []entity.FundingAllocation{
		{
			ID:                   "alloc-1",
			FundingSourceID:      "fs-1",
			AccountID:            "acc-1",
			AllocationPercentage: "0.600000",
			AllocatedAmount:      "300.0000",
		},
		{
			ID:                   "alloc-2",
			FundingSourceID:      "fs-2",
			AccountID:            "acc-1",
			AllocationPercentage: "0.400000",
			AllocatedAmount:      "200.0000",
		},
	}

	sources := map[string]aggregate.FundingSource{
		"fs-1": {
			ID:               "fs-1",
			UtilizedFacility: "1300.0000",
		},
		"fs-2": {
			ID:               "fs-2",
			UtilizedFacility: "2200.0000",
		},
	}

	updatedAllocs := make(map[string]entity.FundingAllocation)
	updatedSources := make(map[string]aggregate.FundingSource)

	fakeRepo := &FakeFundingRepository{
		ListAllocationsFunc: func(ctx context.Context, accountID string) ([]entity.FundingAllocation, error) {
			return allocs, nil
		},
		UpdateAllocFunc: func(ctx context.Context, allocation *entity.FundingAllocation) error {
			updatedAllocs[allocation.ID] = *allocation
			return nil
		},
		GetSourceByIDFunc: func(ctx context.Context, id string) (*aggregate.FundingSource, error) {
			src := sources[id]
			return &src, nil
		},
		UpdateSourceFunc: func(ctx context.Context, source *aggregate.FundingSource) error {
			updatedSources[source.ID] = *source
			return nil
		},
	}
	fUow := &FakeUnitOfWork{fundingRepo: fakeRepo}
	account := &aggregate.CreditAccount{ID: "acc-1"}

	err := WireReversalFunding(context.Background(), fUow, account, decimal.FromInt(500))
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Verify reversal splits (60/40 of 500 => 300 and 200)
	if !decimal.ParseOrZero(updatedAllocs["alloc-1"].AllocatedAmount).Equal(decimal.MustParse("600")) {
		t.Errorf("Expected alloc-1 allocated amount to be 600, got %s", updatedAllocs["alloc-1"].AllocatedAmount)
	}
	if !decimal.ParseOrZero(updatedAllocs["alloc-2"].AllocatedAmount).Equal(decimal.MustParse("400")) {
		t.Errorf("Expected alloc-2 allocated amount to be 400, got %s", updatedAllocs["alloc-2"].AllocatedAmount)
	}

	// Verify utilized facility increments
	if !decimal.ParseOrZero(updatedSources["fs-1"].UtilizedFacility).Equal(decimal.MustParse("1600")) {
		t.Errorf("Expected fs-1 utilized facility to be 1600, got %s", updatedSources["fs-1"].UtilizedFacility)
	}
	if !decimal.ParseOrZero(updatedSources["fs-2"].UtilizedFacility).Equal(decimal.MustParse("2400")) {
		t.Errorf("Expected fs-2 utilized facility to be 2400, got %s", updatedSources["fs-2"].UtilizedFacility)
	}
}
