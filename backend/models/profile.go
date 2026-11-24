package models

import "time"

// UserProfile represents user profile metadata and avatar URL in Selada PostgreSQL (master.tb_user_profile)
type UserProfile struct {
	Username    string    `gorm:"column:username;primaryKey" json:"username"`
	EmployeeID  *int      `gorm:"column:employee_id" json:"employee_id"`
	DisplayName string    `gorm:"column:display_name" json:"display_name"`
	Phone       string    `gorm:"column:phone" json:"phone"`
	Bio         string    `gorm:"column:bio" json:"bio"`
	AvatarURL   string    `gorm:"column:avatar_url" json:"avatar_url"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updated_at"`
}

// TableName overrides the default table name for UserProfile
func (UserProfile) TableName() string {
	return "master.tb_user_profile"
}
