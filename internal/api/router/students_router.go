package router

import (
	"net/http"
	"restapi/internal/api/handlers"
)
func studentsRouter() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /students", handlers.GetStudentsHandler)
	mux.HandleFunc("POST /students", handlers.PostStudentHandler)
	mux.HandleFunc("PATCH /students", handlers.UpdateStudentsHandler)
	mux.HandleFunc("DELETE /students", handlers.DeleteStudentsdHandler)

	mux.HandleFunc("GET /students/{id}", handlers.GetStudentByIdHandler)
	mux.HandleFunc("PUT /students/{id}", handlers.PutStudentByIdHandler)
	mux.HandleFunc("PATCH /students/{id}", handlers.UpdateStudentByIdHandler)
	mux.HandleFunc("DELETE /students/{id}", handlers.DeleteStudentByIdHandler)

	return mux
}
