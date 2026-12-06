// models/course.go
package models

import "time"

type Course struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	CourseCode string     `gorm:"uniqueIndex;size:16;not null" json:"course_code"`
	Name       string     `gorm:"size:64;not null" json:"name"`
	Teacher    string     `gorm:"size:32;not null" json:"teacher"`
	Credit     float32    `gorm:"type:decimal(3,1);not null" json:"credit"`
	Semester   string     `gorm:"size:16;not null;index" json:"semester"`
	CreatedAt  time.Time  `json:"created_at"`
}

func (Course) TableName() string {
	return "courses"
}
