package user

import (
	"net/http"
	"github.com/gorilla/mux"
)

type Handler struct {
}

func NewHandler() *Handler {

	return &Handler{}
}

func (h *Handler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/login", h.loginHandler).Methods("POST")
	router.HandleFunc("/register", h.registerHandler).Methods("POST")
}

func (h *Handler) loginHandler(w http.ResponseWriter, r *http.Request) {
	// Handle user login
}

func (h *Handler) registerHandler(w http.ResponseWriter, r *http.Request) {
	// Handle user registration
}