package router

import (
    "database/sql"
    "net/http"
    "github.com/go-chi/chi/v5"
    "your-app/internal/handler"
    "your-app/internal/repository"
    "your-app/internal/service"
)

func New(db *sql.DB) http.Handler {
    r := chi.NewRouter()
    repo := repository.NewUserRepository(db)
    svc := service.NewUserService(repo)
    uh := handler.NewUserHandler(svc)
    r.Mount("/users", uh.Routes())
    return r
}

