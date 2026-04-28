package user

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
)

type UserHandler struct {
	svc    *Service
	logger *slog.Logger
}

func NewUserHandler(logger *slog.Logger, svc *Service) *UserHandler {
	return &UserHandler{svc: svc, logger: logger}
}

func (h *UserHandler) NewRouter() http.Handler {
	router := http.NewServeMux()

	router.HandleFunc("POST /create", h.HandleCreate)

	return router
}

func (h *UserHandler) HandleCreate(w http.ResponseWriter, r *http.Request) {
	jd := json.NewDecoder(r.Body)

	u := User{}

	err := jd.Decode(&u)
	if err != nil {
		h.logger.Error("cannot decode JSON", slog.String("error", err.Error()))
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	id, err := h.svc.CreateUser(r.Context(), u)
	if err != nil {
		h.logger.Error("cannot create user", slog.String("error", err.Error()))
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	// Normally you'd want to encode JSON but this works for demo purposes.
	fmt.Fprintf(w, `{ "id": %d }`, id)
}
