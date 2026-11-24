package models

import "time"

// Notification represents a persistent user notification in Selada PostgreSQL (audit.tb_notification)
type Notification struct {
	ID                int64      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	RecipientUsername string     `gorm:"column:recipient_username" json:"recipient_username"`
	SenderUsername    string     `gorm:"column:sender_username" json:"sender_username"`
	Category          string     `gorm:"column:category" json:"category"`
	Type              string     `gorm:"column:type" json:"type"`
	Title             string     `gorm:"column:title" json:"title"`
	Message           string     `gorm:"column:message" json:"message"`
	CustomerName      string     `gorm:"column:customer_name" json:"customer_name"`
	ReminderDate      *time.Time `gorm:"column:reminder_date" json:"reminder_date"`
	TargetLink        string     `gorm:"column:target_link" json:"target_link"`
	RefKey            string     `gorm:"column:ref_key" json:"ref_key"`
	IsRead            bool       `gorm:"column:is_read" json:"is_read"`
	CreatedAt         time.Time  `gorm:"column:created_at" json:"created_at"`
	ReadAt            *time.Time `gorm:"column:read_at" json:"read_at"`
}

// TableName overrides the default table name for Notification
func (Notification) TableName() string {
	return "audit.tb_notification"
}
