package model

import (
	"time"
)

type (
	FileType string
)

type File struct {
	Id          int       `json:"id"`
	UserId      int       `json:"userId" db:"user_id"`
	ContentType string    `json:"contentType" db:"content_type"`
	Filename    string    `json:"name"`
	Size        int64     `json:"size"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	Url         string    `json:"url" bson:"url,omitempty"`
}
