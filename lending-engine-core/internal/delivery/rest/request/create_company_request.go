package request

type CreateCompanyRequest struct {
	Name string `json:"name" validate:"required"`
}
