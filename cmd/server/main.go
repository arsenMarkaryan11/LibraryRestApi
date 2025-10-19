package main

import (
	"fmt"
	"lidraryRestApi/https"
	"lidraryRestApi/repository"
)

func main() {

	library := repository.NewLibrary()

	httpHandler := https.NewHTTPHandler(library)

	httpServer := https.NewHTTPServer(httpHandler)

	if err := httpServer.StarServer(); err != nil {
		fmt.Println("failed to start http server:", err)
		return
	}
}
