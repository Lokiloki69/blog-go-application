package models

import "time"

type Post struct {
	ID      uint   `gorm:"primaryKey"`
	Title   string `gorm:"not null"`
	Excerpt string
	Content string `gorm:"type:text;not null"`
	UserID  uint
	User    User

	PublishedAt time.Time
	Published   bool

	CreatedAt time.Time
	UpdatedAt time.Time

	Comments []Comment
	Tags     []Tag `gorm:"many2many:post_tags"`
}
