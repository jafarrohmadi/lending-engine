package usecase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/crediq/core/pkg/util/decimal"
	"strconv"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/analysis"
	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/service"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
)

var (
	ErrProductNotFound      = errors.New("product template not found")
	ErrProductNotSimulation = errors.New("product is not simulation-enabled")
	ErrInvalidPrincipal     = errors.New("invalid principal amount")
	ErrInvalidInterestRate  = errors.New("invalid interest rate override")
)

type PublicCalculationUsecase interface {
	Execute(ctx context.Context, productID string, principalStr string, tenorOverride *int, interestRateOverride *string, rateSchedule []analysis.RateScheduleItem, loanCategory string) ([]entity.InstallmentSchedule, error)
	GetProduct(ctx context.Context, productID string) (*aggregate.CreditProduct, error)
}

type publicCalculationUsecaseImpl struct {
	productRepo repository.ProductRepository
}

func NewPublicCalculationUsecase(productRepo repository.ProductRepository) PublicCalculationUsecase {
	return &publicCalculationUsecaseImpl{
		productRepo: productRepo,
	}
}

func (u *publicCalculationUsecaseImpl) Execute(ctx context.Context, productID string, principalStr string, tenorOverride *int, interestRateOverride *string, rateSchedule []analysis.RateScheduleItem, loanCategory string) ([]entity.InstallmentSchedule, error) {
	product, err := u.productRepo.GetByID(ctx, productID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	if product == nil {
		return nil, ErrProductNotFound
	}

	if !product.IsSimulation {
		return nil, ErrProductNotSimulation
	}

	principal, err := strconv.ParseFloat(principalStr, 64)
	if err != nil || principal <= 0 {
		return nil, ErrInvalidPrincipal
	}

	interestRate, err := strconv.ParseFloat(product.InterestRate, 64)
	if err != nil {
		return nil, fmt.Errorf("failed to parse product interest rate: %w", err)
	}

	if interestRateOverride != nil {
		overrideRate, err := strconv.ParseFloat(*interestRateOverride, 64)
		if err != nil || overrideRate < 0 {
			return nil, ErrInvalidInterestRate
		}
		interestRate = overrideRate
	}

	tenor := product.RepaymentNumberOfInstallments
	if tenorOverride != nil {
		if *tenorOverride <= 0 {
			return nil, errors.New("invalid tenor override")
		}
		tenor = *tenorOverride
	}

	if rateSchedule != nil {
		if errVal := validateRateSchedule(rateSchedule, tenor); errVal != nil {
			return nil, errVal
		}
	}

	interestType := product.InterestType
	if loanCategory == "KTA" || loanCategory == "KKB" {
		interestType = "FLAT"
	} else if loanCategory == "MULTIGUNA" || loanCategory == "KUR" || loanCategory == "KPR_REFINANCING" {
		interestType = "DECLINING_BALANCE"
	}

	params := service.ScheduleParams{
		CompanyID:          product.CompanyID,
		AccountID:          "simulation-account",
		Principal:          decimal.FromFloat(principal),
		InterestRate:       decimal.FromFloat(interestRate),
		InterestType:       interestType,
		Installments:       tenor,
		PeriodUnit:         product.RepaymentPeriodUnit,
		DaysInYear:         product.DaysInYear,
		RepaymentStructure: product.RepaymentStructure,
		StartDate:          time.Now(),
		RateSchedule:       rateSchedule,
	}

	schedules := service.GenerateSchedules(params)
	return schedules, nil
}

func validateRateSchedule(schedule []analysis.RateScheduleItem, tenor int) error {
	if len(schedule) == 0 {
		return errors.New("rate_schedule cannot be empty")
	}
	totalDuration := 0
	for i, tier := range schedule {
		rateVal, err := strconv.ParseFloat(tier.Rate, 64)
		if err != nil || rateVal < 0 {
			return errors.New("invalid interest rate in rate_schedule")
		}

		if i == len(schedule)-1 {
			if tier.DurationMonths != nil {
				return errors.New("the final tier in rate_schedule must have duration_months set to null")
			}
		} else {
			if tier.DurationMonths == nil {
				return errors.New("all non-final tiers in rate_schedule must have duration_months set")
			}
			if *tier.DurationMonths <= 0 {
				return errors.New("duration_months in rate_schedule must be greater than 0")
			}
			totalDuration += *tier.DurationMonths
		}
	}
	if totalDuration >= tenor {
		return errors.New("total duration of fixed rate tiers must be strictly less than total tenor")
	}
	return nil
}

func (u *publicCalculationUsecaseImpl) GetProduct(ctx context.Context, productID string) (*aggregate.CreditProduct, error) {
	product, err := u.productRepo.GetByID(ctx, productID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	if product == nil {
		return nil, ErrProductNotFound
	}
	return product, nil
}
