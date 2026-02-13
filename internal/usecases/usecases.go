package usecases

import (
	"errors"
	"log/slog"
	"rest-api/internal/models"
	"rest-api/internal/repositories"

	"github.com/google/uuid"
)

type UseCases struct {
	repo repositories.Repositories
}

func New(repos *repositories.Repositories) *UseCases {
	return &UseCases{
		repo: *repos,
	}
}

func (u UseCases) GetAll() []models.User {
	users := u.repo.User.GetAll()

	return users
}

func (u UseCases) Add(newUser models.CreateUserRequest) (uuid.UUID, error) {
	exists := u.repo.User.EmailExists(newUser.Email)
	if exists {
		slog.Error("user with this email already exists", newUser.Email)
		return uuid.Nil, errors.New("user already exists")
	}

	repoReq := models.User{
		ID:    uuid.New(),
		Name:  newUser.Name,
		Email: newUser.Email,
	}

	u.repo.User.Add(repoReq)

	return repoReq.ID, nil
}
