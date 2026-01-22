package models

type Product struct {
	ID         uint     `json:"id" gorm:"primaryKey;autoIncrement"`
	Name       string   `json:"name"`
	Price      float64  `json:"price"`
	Stock      int      `json:"stock"`
	CategoryID uint     `json:"category_id"`
	Category   Category `json:"category" gorm:"foreignKey:CategoryID"`
	CreatedAt  int64    `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt  int64    `json:"updated_at" gorm:"autoUpdateTime"`
}
