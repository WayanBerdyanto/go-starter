package server

import (
    "net/http"
    "your-app/internal/config"
    "your-app/internal/router"
    "your-app/pkg/database"
)

func Run() {
    cfg := config.Load()
    db := database.Connect(cfg)
    r := router.New(db)
    _ = http.ListenAndServe(":"+cfg.Port, r)
}

