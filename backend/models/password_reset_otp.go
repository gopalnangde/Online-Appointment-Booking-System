package models

import "time"

// PasswordResetOTP represents the OTP requests stored in the database for password reset.
type PasswordResetOTP struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Email     string    `gorm:"type:varchar(100);index;not null" json:"email"`
	OTP       string    `gorm:"type:varchar(6);not null" json:"otp"`
	ExpiresAt time.Time `gorm:"not null" json:"expires_at"`
	IsUsed    bool      `gorm:"default:false" json:"is_used"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// TableName overrides default GORM table name
func (PasswordResetOTP) TableName() string {
	return "password_reset_otps"
}
