// models/schedule.go
package models

import "time"

type Schedule struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UserID      uint      `gorm:"not null;index:idx_user_week" json:"user_id"`
	CourseID    uint      `gorm:"not null" json:"course_id"`
	Week        uint8     `gorm:"not null;index:idx_user_week" json:"week"`
	DayOfWeek   uint8     `gorm:"not null" json:"day_of_week"`
	StartPeriod uint8     `gorm:"not null" json:"start_period"`
	EndPeriod   uint8     `gorm:"not null" json:"end_period"`
	Classroom   string    `gorm:"size:64" json:"classroom"`
	CreatedAt   time.Time `json:"created_at"`

	// 关联字段：查询时预加载 Course 信息
	Course Course `gorm:"foreignKey:CourseID" json:"course,omitempty"`
}

func (Schedule) TableName() string {
	return "schedules"
}
