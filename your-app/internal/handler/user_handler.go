package handler

import (
    "encoding/json"
    "net/http"
    "strconv"
    "your-app/internal/models"
    "your-app/internal/service"
    "your-app/pkg/response"
    "github.com/go-chi/chi/v5"
)

type UserHandler struct {
    service *service.UserService
}

func NewUserHandler(s *service.UserService) *UserHandler {
    return &UserHandler{service: s}
}

func (h *UserHandler) Routes() http.Handler {
    r := chi.NewRouter()
    r.Get("/", h.list)
    r.Get("/{id}", h.get)
    r.Post("/", h.create)
    r.Put("/{id}", h.update)
    r.Delete("/{id}", h.delete)
    return r
}

func (h *UserHandler) list(w http.ResponseWriter, r *http.Request) {
    users, err := h.service.List(r.Context())
    if err != nil {
        response.Error(w, http.StatusInternalServerError, err.Error())
        return
    }
    response.JSON(w, http.StatusOK, users)
}

func (h *UserHandler) get(w http.ResponseWriter, r *http.Request) {
    id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
    if err != nil {
        response.Error(w, http.StatusBadRequest, "invalid id")
        return
    }
    user, err := h.service.Get(r.Context(), id)
    if err != nil {
        response.Error(w, http.StatusNotFound, err.Error())
        return
    }
    response.JSON(w, http.StatusOK, user)
}

func (h *UserHandler) create(w http.ResponseWriter, r *http.Request) {
    var u models.User
    if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
        response.Error(w, http.StatusBadRequest, "invalid body")
        return
    }
    id, err := h.service.Create(r.Context(), u)
    if err != nil {
        response.Error(w, http.StatusInternalServerError, err.Error())
        return
    }
    response.JSON(w, http.StatusCreated, map[string]int64{"id": id})
}

func (h *UserHandler) update(w http.ResponseWriter, r *http.Request) {
    id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
    if err != nil {
        response.Error(w, http.StatusBadRequest, "invalid id")
        return
    }
    var u models.User
    if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
        response.Error(w, http.StatusBadRequest, "invalid body")
        return
    }
    if err := h.service.Update(r.Context(), id, u); err != nil {
        response.Error(w, http.StatusInternalServerError, err.Error())
        return
    }
    response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *UserHandler) delete(w http.ResponseWriter, r *http.Request) {
    id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
    if err != nil {
        response.Error(w, http.StatusBadRequest, "invalid id")
        return
    }
    if err := h.service.Delete(r.Context(), id); err != nil {
        response.Error(w, http.StatusInternalServerError, err.Error())
        return
    }
    response.JSON(w, http.StatusNoContent, nil)
}

