package models

import "time"

type Announcement struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Title       string    `gorm:"size:128;not null" json:"title"`
	Content     string    `gorm:"type:text;not null" json:"content"`
	Category    string    `gorm:"size:32;not null" json:"category"`
	PublishedAt time.Time `gorm:"not null" json:"published_at"`
}

func (Announcement) TableName() string {
	return "announcements"
}
