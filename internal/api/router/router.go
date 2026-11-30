package router

import (
	"net/http"
	hl "restapi/internal/api/handlers"
)

func Router() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/", hl.RootHandler)

	mux.HandleFunc("GET /teachers/", hl.GetTeachersHandler)
	mux.HandleFunc("POST /teachers/", hl.PostTeacherHandler)
	mux.HandleFunc("PATCH /teachers/", hl.UpdateTeachersHandler)
	mux.HandleFunc("DELETE /teachers/", hl.DeleteTeachersdHandler)

	mux.HandleFunc("GET /teachers/{id}", hl.GetTeacherByIdHandler)
	mux.HandleFunc("PUT /teachers/{id}", hl.PutTeacherHandler)
	mux.HandleFunc("PATCH /teachers/{id}", hl.UpdateTeacherByIdHandler)
	mux.HandleFunc("DELETE /teachers/{id}", hl.DeleteTeacherByIdHandler 	)

	mux.HandleFunc("/students/", hl.StudentHandler)

	mux.HandleFunc("/execs/", hl.ExecHandler)

	return mux
}
