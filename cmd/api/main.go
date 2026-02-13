package main

import (
	"rest-api/internal/handlers"
	"rest-api/internal/repositories"
	"rest-api/internal/usecases"
)

func main() {
	repos := repositories.New()

	useCases := usecases.New(repos)

	h := handlers.New(useCases)

	err := h.Listen(8080)
	if err != nil {
		return
	}
}
