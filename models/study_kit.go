package models

type StudyKitSlot struct {
	Key      string    `json:"key"`
	Label    string    `json:"label"`
	Products []Product `json:"products"`
}

type StudyKitSelection struct {
	ProductIDs   []int `json:"product_ids"`
	BudgetKobo   int64 `json:"budget_kobo"`
	SubtotalKobo int64 `json:"subtotal_kobo"`
}
