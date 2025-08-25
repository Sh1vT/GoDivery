package notes

import (
	"time"
)

// id, title, desc, createdAt
type Note struct{
	ID int //generally faster
	Title string
	Content string
	CreatedAt time.Time
}

