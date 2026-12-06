// models/score.go
package models

import "time"

type Score struct {
	ID       uint      `gorm:"primaryKey" json:"id"`
	UserID   uint      `gorm:"not null;index:idx_user_semester" json:"user_id"`
	CourseID uint      `gorm:"not null" json:"course_id"`
	Score    *float64  `gorm:"type:decimal(5,2)" json:"score"`  // 指针 = 允许 NULL
	Semester string    `gorm:"size:16;not null;index:idx_user_semester" json:"semester"`
	CreatedAt time.Time `json:"created_at"`

	Course Course `gorm:"foreignKey:CourseID" json:"course,omitempty"`
}

func (Score) TableName() string {
	return "scores"
}
