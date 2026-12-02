package router

import (
	"net/http"
	"restapi/internal/api/handlers"
)

func teachersRouter() *http.ServeMux {

	mux := http.NewServeMux()

	mux.HandleFunc("GET /teachers", handlers.GetTeachersHandler)
	mux.HandleFunc("POST /teachers", handlers.PostTeacherHandler)
	mux.HandleFunc("PATCH /teachers", handlers.UpdateTeachersHandler)
	mux.HandleFunc("DELETE /teachers", handlers.DeleteTeachersdHandler)

	mux.HandleFunc("GET /teachers/{id}", handlers.GetTeacherByIdHandler)
	mux.HandleFunc("PUT /teachers/{id}", handlers.PutTeacherByIdHandler)
	mux.HandleFunc("PATCH /teachers/{id}", handlers.UpdateTeacherByIdHandler)
	mux.HandleFunc("DELETE /teachers/{id}", handlers.DeleteTeacherByIdHandler)

	mux.HandleFunc("GET /teachers/{id}/students", handlers.GetStudentsByTeacherId)
	mux.HandleFunc("GET /teachers/{id}/studentcount", handlers.GetStudentsCountByTeacherId)

	return mux
}
