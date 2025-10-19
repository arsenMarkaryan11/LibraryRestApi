package repository

import (
	"time"
)

type Book struct {
	Title     string `json:"title"`
	Author    string `json:"author"`
	CountPage int    `json:"countPage"`
	IsRead    bool

	TimeAdded   time.Time
	TimeReading *time.Time
}

func NewBook(title, author string, countPage int) Book {
	return Book{
		Title:       title,
		Author:      author,
		CountPage:   countPage,
		IsRead:      false,
		TimeAdded:   time.Now(),
		TimeReading: nil,
	}
}
func (b *Book) Read() error {
	if b.IsRead {
		return ErrBookAlreadyRead
	}

	b.IsRead = true
	now := time.Now()
	b.TimeReading = &now

	return nil
}
func (b *Book) UnRead() error {
	if !b.IsRead {
		return ErrBookNotYetRead
	}

	b.IsRead = false
	b.TimeReading = nil

	return nil
}
