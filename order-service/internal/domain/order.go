package domain

import "time"

type OrderStatus string

const (
	StatusPending    OrderStatus = "PENDING"
	StatusProcessing OrderStatus = "PROCESSING"
	StatusCompleted  OrderStatus = "COMPLETED"
	StatusFailed     OrderStatus = "FAILED"
)

type Order struct {
	ID         string `gorm:"primaryKey;type:varchar(36)"`
	ProductID  string `gorm:"type:varchar(36);index"`
	TotalPrice int64
	Status     OrderStatus `gorm:"type:varchar(20)"`
	CreatedAt  time.Time
}
