package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	server := chi.NewRouter()

	server.Use(middleware.Logger)

	server.Get("/", func(response http.ResponseWriter, request *http.Request) {
		_, err := response.Write([]byte("Hello World"))
		if err != nil {
			panic(err)
		}
	})

	err := http.ListenAndServe(":8080", server)
	if err != nil {
		panic(err)
	}
}
