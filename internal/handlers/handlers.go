package handlers

import (
	"fmt"
	"log/slog"
	"net/http"
	"rest-api/internal/usecases"
	"strconv"
)

type Handlers struct {
	useCases *usecases.UseCases
}

func New(useCases *usecases.UseCases) *Handlers {
	return &Handlers{useCases: useCases}
}

func (h Handlers) Listen(port int) error {
	h.registerUserEndpoints()

	slog.Info("Listening on port " + strconv.Itoa(port))

	return http.ListenAndServe(
		fmt.Sprintf(":%d", port),
		nil,
	)
}
