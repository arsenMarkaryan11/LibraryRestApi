package https

import (
	"errors"
	"github.com/go-chi/chi"
	"net/http"
)

type HTTPServer struct {
	httpHandler *HTTPHandler
}

func NewHTTPServer(httpHandler *HTTPHandler) *HTTPServer {
	return &HTTPServer{
		httpHandler: httpHandler,
	}
}

func (s *HTTPServer) StarServer() error {

	router := chi.NewRouter()

	router.Post("/books", s.httpHandler.HandleAddBook)
	router.Get("/books/{title}", s.httpHandler.HandleGetBook)
	router.Get("/books", s.httpHandler.HandleGetBooksSort)       // передаем в Query-параметрах способ сортировки
	router.Patch("/books/{title}", s.httpHandler.HandleReadBook) // передаем в теле запроса что меняем и на что
	router.Delete("/books/{title}", s.httpHandler.HandleDeleteBook)

	err := http.ListenAndServe(":9091", router)
	if err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
	return nil
}
