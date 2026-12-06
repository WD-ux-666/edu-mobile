// models/user.go
// Node.js 对应：Mongoose 的 User schema
package models

import (
	"time"
)

// User 对应表 users
type User struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	Username  string     `gorm:"uniqueIndex;size:32;not null" json:"username"`
	Password  string     `gorm:"size:128;not null" json:"-"`  // json:"-" = 不返回给前端
	Name      string     `gorm:"size:32;not null" json:"name"`
	Role      string     `gorm:"size:16;default:student" json:"role"`
	College   string     `gorm:"size:64" json:"college"`
	Major     string     `gorm:"size:64" json:"major"`
	Grade     string     `gorm:"size:16" json:"grade"`
	ClassName string     `gorm:"size:32" json:"class_name"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// TableName 告诉 GORM 表名（否则默认用 users 的复数，这里保持一致）
func (User) TableName() string {
	return "users"
}
