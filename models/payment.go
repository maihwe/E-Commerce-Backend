package models

type PaymentTarget struct {
	OrderID          int    `json:"order_id"`
	AuthorizationURL string `json:"authorization_url"`
	Reference        string `json:"reference"`
	AmountKobo       int64  `json:"amount_kobo"`
}
