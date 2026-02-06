package models

type TransactionDetail struct {
	ID            uint        `json:"id" gorm:"primaryKey;autoIncrement"`
	TransactionID uint        `json:"transaction_id"`
	Transaction   Transaction `json:"-" gorm:"foreignKey:TransactionID"`
	ProductID     uint        `json:"product_id"`
	Product       Product     `json:"product" gorm:"foreignKey:ProductID"`
	Quantity      int         `json:"quantity"`
	TotalPrice    float64     `json:"total_price"`
	CreatedAt     int64       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     int64       `json:"updated_at" gorm:"autoUpdateTime"`
}
