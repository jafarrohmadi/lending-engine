package core_engine

import (
	"github.com/crediq/core/api/routes"
	"github.com/crediq/core/internal/pkg/core-engine/application/integration"
	"github.com/crediq/core/internal/pkg/core-engine/controller"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/crediq/core/internal/pkg/core-engine/worker"
	"github.com/go-chi/chi/v5"
	"go.uber.org/fx"
)

// CoreModule provides repositories, usecases, controllers, and workers without HTTP route registration.
// Worker binaries (cmd/cron, cmd/consumer) include CoreModule directly.
var CoreModule = fx.Options(
	fx.Provide(
		repository.NewTransactionManager,
		repository.NewAccountRepository,
		repository.NewTransactionRepository,
		repository.NewFundingRepository,
		repository.NewScheduleRepository,
		repository.NewPaymentRepository,
		repository.NewBillingStatementRepository,
		repository.NewOutboxRepository,
		repository.NewJournalRepository,
		repository.NewProductRepository,

		func() *integration.OutboxMapper {
			return integration.NewOutboxMapper(integration.DefaultMappers()...)
		},

		usecase.NewOriginateAccountUsecase,
		usecase.NewDisburseLoanUsecase,
		usecase.NewRecordPaymentUsecase,
		usecase.NewCreateTransactionUsecase,
		usecase.NewCreateFundingSourceUsecase,
		usecase.NewCalculateEODUsecase,
		usecase.NewReversePaymentUsecase,
		usecase.NewGetAccountUsecase,
		usecase.NewListSchedulesUsecase,
		usecase.NewListPaymentsUsecase,
		usecase.NewListTransactionsUsecase,
		usecase.NewListStatementsUsecase,
		usecase.NewFreezeAccountUsecase,
		usecase.NewWriteOffAccountUsecase,
		usecase.NewJournalUsecase,
		usecase.NewDrawdownUsecase,
		usecase.NewEarlySettlementUsecase,
		usecase.NewRestructureUsecase,
		usecase.NewPublicCalculationUsecase,

		controller.NewOriginateAccountController,
		controller.NewDisburseLoanController,
		controller.NewRecordPaymentController,
		controller.NewCreateTransactionController,
		controller.NewCreateFundingSourceController,
		controller.NewReversePaymentController,
		controller.NewGetAccountController,
		controller.NewListAccountsController,
		controller.NewListSchedulesController,
		controller.NewListPaymentsController,
		controller.NewListTransactionsController,
		controller.NewListStatementsController,
		controller.NewFreezeAccountController,
		controller.NewWriteOffAccountController,
		controller.NewCalculateEODController,
		controller.NewJournalController,
		controller.NewDrawdownController,
		controller.NewEarlySettlementController,
		controller.NewRestructureController,
		controller.NewPublicCalculationController,

		worker.NewOutboxRelayWorker,
	),
)

// Module wires CoreModule plus HTTP route registration and the outbox relay worker for cmd/http.
var Module = fx.Options(
	CoreModule,
	fx.Invoke(registerAccountRoutes),
	fx.Invoke(registerScheduleRoutes),
	fx.Invoke(registerPaymentRoutes),
	fx.Invoke(registerTransactionRoutes),
	fx.Invoke(registerStatementRoutes),
	fx.Invoke(registerFundingRoutes),
	fx.Invoke(registerEODRoutes),
	fx.Invoke(registerJournalRoutes),
	fx.Invoke(registerDrawdownRoutes),
	fx.Invoke(registerSettlementRoutes),
	fx.Invoke(registerPublicRoutes),
	fx.Invoke(func(w worker.OutboxRelayWorker) {}),
)

func registerAccountRoutes(
	v1 routes.V1Router,
	originateAccount *controller.OriginateAccountController,
	disburseLoan *controller.DisburseLoanController,
	freezeAccount *controller.FreezeAccountController,
	writeOffAccount *controller.WriteOffAccountController,
	getAccount *controller.GetAccountController,
	listAccounts *controller.ListAccountsController,
) {
	v1.Post("/credit-accounts", originateAccount.Handle)
	v1.Get("/credit-accounts", listAccounts.Handle)
	v1.Post("/credit-accounts/{id}/disburse", disburseLoan.Handle)
	v1.Patch("/credit-accounts/{id}/freeze", freezeAccount.HandleFreeze)
	v1.Patch("/credit-accounts/{id}/unfreeze", freezeAccount.HandleUnfreeze)
	v1.Post("/credit-accounts/{id}/write-off", writeOffAccount.Handle)
	v1.Get("/credit-accounts/{id}", getAccount.Handle)
}

func registerScheduleRoutes(
	v1 routes.V1Router,
	listSchedules *controller.ListSchedulesController,
) {
	v1.Get("/credit-accounts/{id}/schedule", listSchedules.Handle)
}

func registerPaymentRoutes(
	v1 routes.V1Router,
	recordPayment *controller.RecordPaymentController,
	reversePayment *controller.ReversePaymentController,
	listPayments *controller.ListPaymentsController,
) {
	v1.Post("/credit-accounts/{id}/payments", recordPayment.Handle)
	v1.Get("/credit-accounts/{id}/payments", listPayments.Handle)
	v1.Post("/payments/{id}/reverse", reversePayment.Handle)
}

func registerTransactionRoutes(
	v1 routes.V1Router,
	createTxn *controller.CreateTransactionController,
	listTransactions *controller.ListTransactionsController,
) {
	v1.Post("/transactions", createTxn.Handle)
	v1.Get("/credit-accounts/{id}/transactions", listTransactions.Handle)
}

func registerStatementRoutes(
	v1 routes.V1Router,
	listStatements *controller.ListStatementsController,
) {
	v1.Get("/credit-accounts/{id}/statements", listStatements.Handle)
}

func registerFundingRoutes(
	v1 routes.V1Router,
	createFunding *controller.CreateFundingSourceController,
) {
	v1.Post("/funding", createFunding.Handle)
}

func registerEODRoutes(
	v1 routes.V1Router,
	calculateEOD *controller.CalculateEODController,
) {
	v1.Post("/eod/calculate", calculateEOD.Handle)
}

func registerJournalRoutes(
	v1 routes.V1Router,
	journalCtrl *controller.JournalController,
) {
	v1.Get("/journal-entries", journalCtrl.Handle)
}

func registerDrawdownRoutes(
	v1 routes.V1Router,
	drawCtrl *controller.DrawdownController,
) {
	v1.Post("/credit-accounts/{id}/drawdowns/authorize", drawCtrl.Authorize)
	v1.Post("/credit-accounts/{id}/drawdowns/{drawdown_id}/settle", drawCtrl.Settle)
}

func registerSettlementRoutes(
	v1 routes.V1Router,
	settleCtrl *controller.EarlySettlementController,
	restructureCtrl *controller.RestructureController,
) {
	v1.Get("/credit-accounts/{id}/early-settlement-quote", settleCtrl.GetQuote)
	v1.Post("/credit-accounts/{id}/early-settle", settleCtrl.Settle)
	v1.Post("/credit-accounts/{id}/restructure", restructureCtrl.Handle)
}

func registerPublicRoutes(
	r *chi.Mux,
	publicCalcCtrl *controller.PublicCalculationController,
) {
	r.Post("/public/v1/calculate", publicCalcCtrl.Handle)
	r.Post("/public/v1/simulate-extra-payment", publicCalcCtrl.HandleSimulateExtraPayment)
	r.Post("/public/v1/compare-tenors", publicCalcCtrl.HandleCompareTenors)
}
