package repository

import (
	"slices"
)

type Library struct {
	books map[string]Book
}

func NewLibrary() *Library {
	return &Library{
		books: make(map[string]Book),
	}
}

func (b *Library) AddBook(book Book) error {

	_, ok := b.books[book.Title]
	if ok {
		return ErrBookAlreadyExist
	}

	b.books[book.Title] = book
	return nil
}

func (b *Library) GetBook(title string) (Book, error) {

	if _, ok := b.books[title]; !ok {
		return Book{}, ErrBookNotExist
	}
	return b.books[title], nil
}

func (b *Library) GetBooksSorted(sortedBy string) ([]Book, error) {

	books := make([]Book, 0, len(b.books))
	for _, v := range b.books {
		books = append(books, v)
	}

	switch sortedBy {
	case "author":
		sortByAuthor(books)
	case "title":
		sortByTitle(books)
	case "read":
		sortByRead(books)
	default:
		return nil, ErrInvalidParam
	}

	return books, nil
}

func (b *Library) ReadBook(title string) error {

	book, ok := b.books[title]
	if !ok {
		return ErrBookNotExist
	}

	if err := book.Read(); err != nil {
		return err
	}

	b.books[title] = book
	return nil
}

func (b *Library) UnReadBook(title string) error {
	book, ok := b.books[title]
	if !ok {
		return ErrBookNotExist
	}

	if err := book.UnRead(); err != nil {
		return err
	}

	b.books[title] = book
	return nil
}

func (b *Library) DeleteBook(title string) error {
	_, ok := b.books[title]
	if !ok {
		return ErrBookNotExist
	}

	delete(b.books, title)

	return nil
}

//

func sortByTitle(books []Book) {
	slices.SortFunc(books, func(a, b Book) int {
		switch {
		case a.Title > b.Title:
			return 1
		case a.Title < b.Title:
			return -1
		default:
			return 0
		}
	})
}
func sortByAuthor(books []Book) {
	slices.SortFunc(books, func(a, b Book) int {
		switch {
		case a.Author > b.Author:
			return 1
		case a.Author < b.Author:
			return -1
		default:
			return 0
		}
	})
}
func sortByRead(books []Book) {
	slices.SortFunc(books, func(a, b Book) int {
		switch {
		case a.IsRead && !b.IsRead:
			return -1
		case a.IsRead == b.IsRead:
			return 0
		default:
			return 1
		}
	})
}
