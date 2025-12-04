package api

import (
	"database/sql"
	"log"
	"net/http"
	"restapi/service/user"

	"github.com/gorilla/mux"
)

type APIServer struct {
	addr string
	db      *sql.DB
}

func  NewAPIServer(addr string, db *sql.DB) *APIServer {
	return &APIServer{
		addr: addr,
		db:      db,
	}
}

func (s *APIServer) Run() error {
	router := mux.NewRouter()
	subRouter := router.PathPrefix("/api/v1").Subrouter()

	// Here you would set up your routes, e.g.:
	// subRouter.HandleFunc("/users", s.handleUsers).Methods("GET")

	userHandler := user.NewHandler()
	userHandler.RegisterRoutes(subRouter)

	log.Println("Listening on", s.addr)
	log.Println("Database on", s.db)


	return http.ListenAndServe(s.addr, router)
}