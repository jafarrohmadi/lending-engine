package module

import (
	"github.com/crediq/core/api/routes"
	"github.com/crediq/core/internal/pkg/module/controller"
	"github.com/crediq/core/internal/pkg/module/repository"
	"github.com/crediq/core/internal/pkg/module/usecase"
	"go.uber.org/fx"
)

// CoreModule provides platform repositories and usecases without HTTP route registration.
var CoreModule = fx.Options(
	fx.Provide(
		repository.NewTransactionManager,
		repository.NewCompanyRepository,
		repository.NewProductRepository,
		repository.NewCollectionRepository,
		repository.NewWebhookRepository,
		repository.NewOutboxRepository,

		usecase.NewCreateCompanyUsecase,
		usecase.NewCreateProductUsecase,
		usecase.NewListProductsUsecase,
		usecase.NewGetProductUsecase,
		usecase.NewCreateCollectionCaseUsecase,
		usecase.NewListCollectionsUsecase,
		usecase.NewGetCollectionCaseUsecase,
		usecase.NewCreateCollectionActionUsecase,
		usecase.NewRegisterWebhookUsecase,
		usecase.NewProcessOutboxUsecase,

		controller.NewCreateCompanyController,
		controller.NewCreateProductController,
		controller.NewListProductsController,
		controller.NewGetProductController,
		controller.NewCreateCollectionCaseController,
		controller.NewListCollectionsController,
		controller.NewGetCollectionCaseController,
		controller.NewCreateCollectionActionController,
		controller.NewRegisterWebhookController,
	),
)

// Module wires CoreModule plus HTTP route registration for cmd/http.
var Module = fx.Options(
	CoreModule,
	fx.Invoke(registerCompanyRoutes),
	fx.Invoke(registerProductRoutes),
	fx.Invoke(registerCollectionRoutes),
	fx.Invoke(registerWebhookRoutes),
)

func registerCompanyRoutes(
	v1 routes.V1Router,
	createCompany *controller.CreateCompanyController,
) {
	v1.Post("/companies", createCompany.Handle)
}

func registerProductRoutes(
	v1 routes.V1Router,
	createProduct *controller.CreateProductController,
	listProducts *controller.ListProductsController,
	getProduct *controller.GetProductController,
) {
	v1.Post("/products", createProduct.Handle)
	v1.Get("/products", listProducts.Handle)
	v1.Get("/products/{id}", getProduct.Handle)
}


func registerCollectionRoutes(
	v1 routes.V1Router,
	createCase *controller.CreateCollectionCaseController,
	listCases *controller.ListCollectionsController,
	getCase *controller.GetCollectionCaseController,
	createAction *controller.CreateCollectionActionController,
) {
	v1.Post("/collections", createCase.Handle)
	v1.Get("/collections", listCases.Handle)
	v1.Get("/collections/{id}", getCase.Handle)
	v1.Post("/collections/{case_id}/actions", createAction.Handle)
}

func registerWebhookRoutes(
	v1 routes.V1Router,
	registerWebhook *controller.RegisterWebhookController,
) {
	v1.Post("/webhooks", registerWebhook.Handle)
}
