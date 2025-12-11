package router

import (
	"database/sql"
	"net/http"
	"your-app/internal/handler"
	"your-app/internal/repository"
	"your-app/internal/service"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"
)

func New(db *sql.DB) http.Handler {
	r := chi.NewRouter()
	repo := repository.NewUserRepository(db)
	svc := service.NewUserService(repo)
	uh := handler.NewUserHandler(svc)
	r.Mount("/users", uh.Routes())

	r.Mount("/openapi", http.StripPrefix("/openapi", http.FileServer(http.Dir("openapi"))))
	r.Get("/swagger/*", httpSwagger.Handler(httpSwagger.URL("/openapi/openapi.json")))
	return r
}
