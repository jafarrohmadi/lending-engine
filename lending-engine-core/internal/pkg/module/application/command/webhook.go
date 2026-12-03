package command

type RegisterWebhookCommand struct {
	CompanyID string
	URL       string
	Events    []string
}
