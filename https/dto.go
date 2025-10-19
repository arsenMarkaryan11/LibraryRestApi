package https

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

type dtoBook struct {
	Title     string
	Author    string
	CountPage int
}

type errDto struct {
	Message string
	Time    time.Time
}

type IsReadBook struct {
	IsRead bool `json:"isRead"`
}

func (e errDto) ToString() string {
	b, err := json.MarshalIndent(e, "", "	")
	if err != nil {
		panic(err)
	}
	return string(b)
}

func writeErr(w http.ResponseWriter, err error, code int) {
	errDto := errDto{
		Message: err.Error(),
		Time:    time.Now(),
	}
	http.Error(w, errDto.ToString(), code)
}

func (b dtoBook) ValidateDto() error {

	if b.Title == "" {
		return errors.New("title book is empty")
	}
	if b.Author == "" {
		return errors.New("author book is empty")
	}
	if b.CountPage < 1 {
		return errors.New("page count book is invalid")
	}

	return nil
}
