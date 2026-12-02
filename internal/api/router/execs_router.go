package router

import (
	"net/http"
	"restapi/internal/api/handlers"
)

func execsRouter() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /execs", handlers.GetExecsHandler)
	mux.HandleFunc("POST /execs", handlers.PostExecHandler)
	mux.HandleFunc("PATCH /execs", handlers.UpdateExecsHandler)
	mux.HandleFunc("DELETE /execs", handlers.DeleteExecsHandler)
	mux.HandleFunc("POST /execs/login", handlers.LoginHandler)
	mux.HandleFunc("POST /execs/logout", handlers.LogoutHandler)

	mux.HandleFunc("GET /execs/{id}", handlers.GetExecByIdHandler)
	mux.HandleFunc("PUT /execs/{id}", handlers.PutExecByIdHandler)
	mux.HandleFunc("PATCH /execs/{id}", handlers.UpdateExecByIdHandler)
	mux.HandleFunc("DELETE /execs/{id}", handlers.DeleteExecByIdHandler)

	return mux
}
