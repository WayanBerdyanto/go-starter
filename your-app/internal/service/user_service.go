package service

import (
    "context"
    "your-app/internal/models"
    "your-app/internal/repository"
)

type UserService struct {
    repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
    return &UserService{repo: repo}
}

func (s *UserService) List(ctx context.Context) ([]models.User, error) {
    return s.repo.List(ctx)
}

func (s *UserService) Get(ctx context.Context, id int64) (models.User, error) {
    return s.repo.Get(ctx, id)
}

func (s *UserService) Create(ctx context.Context, u models.User) (int64, error) {
    return s.repo.Create(ctx, u)
}

func (s *UserService) Update(ctx context.Context, id int64, u models.User) error {
    return s.repo.Update(ctx, id, u)
}

func (s *UserService) Delete(ctx context.Context, id int64) error {
    return s.repo.Delete(ctx, id)
}

