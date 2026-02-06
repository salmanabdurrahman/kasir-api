package models

type Transaction struct {
	ID          uint    `json:"id" gorm:"primaryKey;autoIncrement"`
	TotalAmount float64 `json:"total_amount"`
	CreatedAt   int64   `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   int64   `json:"updated_at" gorm:"autoUpdateTime"`
}
