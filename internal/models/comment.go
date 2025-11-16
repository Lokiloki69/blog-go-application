package models

import "time"

type Comment struct {
	ID             uint   `gorm:"primaryKey"`
	Name           string `gorm:"not null"`
	Email          string `gorm:"not null"`
	CommentContent string `gorm:"type:text;not null"`

	PostID uint
	Post   Post

	CreatedAt time.Time
	UpdatedAt time.Time
}
