package https

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/go-chi/chi"
	"lidraryRestApi/repository"
	"net/http"
)

type HTTPHandler struct {
	library *repository.Library
}

func NewHTTPHandler(library *repository.Library) *HTTPHandler {
	return &HTTPHandler{
		library: library,
	}
}

// - pattern: "/books"
// - code status: 201
// - response: book, error

func (h *HTTPHandler) HandleAddBook(w http.ResponseWriter, r *http.Request) {

	var DTOBook dtoBook

	if err := json.NewDecoder(r.Body).Decode(&DTOBook); err != nil {
		writeErr(w, err, http.StatusBadRequest)
		return
	}

	fmt.Println("title:", DTOBook.Title)
	if err := DTOBook.ValidateDto(); err != nil {
		writeErr(w, err, 400)
		return
	}

	book := repository.NewBook(DTOBook.Title, DTOBook.Author, DTOBook.CountPage)

	if err := h.library.AddBook(book); err != nil {
		if errors.Is(err, repository.ErrBookAlreadyExist) {
			writeErr(w, err, http.StatusConflict)
		} else {
			writeErr(w, err, http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(book); err != nil {
		writeErr(w, err, http.StatusInternalServerError)
		fmt.Println("failed write json in response body HTTP:", err)
		return
	}
}

func (h *HTTPHandler) HandleGetBook(w http.ResponseWriter, r *http.Request) {

	title := chi.URLParam(r, "title")

	book, err := h.library.GetBook(title)
	if err != nil {
		if errors.Is(err, repository.ErrBookNotExist) {
			writeErr(w, err, http.StatusNotFound)
		} else {
			writeErr(w, err, http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(book); err != nil {
		fmt.Println("failed write json in response body:", err)
		writeErr(w, err, http.StatusInternalServerError)
		return
	}

}

func (h *HTTPHandler) HandleGetBooksSort(w http.ResponseWriter, r *http.Request) {

	sortBy := r.URL.Query().Get("sort")

	books, err := h.library.GetBooksSorted(sortBy)
	if err != nil {
		if errors.Is(err, repository.ErrInvalidParam) {
			writeErr(w, err, http.StatusBadRequest)
		} else {
			writeErr(w, err, http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(books); err != nil {
		fmt.Println("failed write json in response body:", err)
		writeErr(w, err, http.StatusInternalServerError)
		return
	}
}

func (h *HTTPHandler) HandleReadBook(w http.ResponseWriter, r *http.Request) {

	var isReadBook IsReadBook

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&isReadBook); err != nil {
		writeErr(w, err, http.StatusBadRequest)
		return
	}

	title := chi.URLParam(r, "title")

	var err error

	if isReadBook.IsRead {
		err = h.library.ReadBook(title)
	} else {
		err = h.library.UnReadBook(title)
	}
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrBookNotExist):
			writeErr(w, err, http.StatusNotFound)
		case errors.Is(err, repository.ErrBookAlreadyRead),
			errors.Is(err, repository.ErrBookNotYetRead):
			writeErr(w, err, http.StatusBadRequest)
		default:
			writeErr(w, err, http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")

	book, err := h.library.GetBook(title)
	if err != nil {
		writeErr(w, err, http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(w).Encode(book); err != nil {
		fmt.Println("failed write book in HTTP response body")
		writeErr(w, err, http.StatusInternalServerError)
		return
	}
}

func (h *HTTPHandler) HandleDeleteBook(w http.ResponseWriter, r *http.Request) {

	title := chi.URLParam(r, "title")

	if err := h.library.DeleteBook(title); err != nil {
		if errors.Is(err, repository.ErrBookNotExist) {
			writeErr(w, err, http.StatusNotFound)
		} else {
			writeErr(w, err, http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
