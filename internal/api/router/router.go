package router

import (
	"net/http"
	hl "restapi/internal/api/handlers"
)

func Router() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /root", hl.RootHandler)

	//----------------------TEACHERS-----------------------------

	mux.HandleFunc("GET /teachers", hl.GetTeachersHandler)
	mux.HandleFunc("POST /teachers", hl.PostTeacherHandler)
	mux.HandleFunc("PATCH /teachers", hl.UpdateTeachersHandler)
	mux.HandleFunc("DELETE /teachers", hl.DeleteTeachersdHandler)

	mux.HandleFunc("GET /teachers/{id}", hl.GetTeacherByIdHandler)
	mux.HandleFunc("PUT /teachers/{id}", hl.PutTeacherByIdHandler)
	mux.HandleFunc("PATCH /teachers/{id}", hl.UpdateTeacherByIdHandler)
	mux.HandleFunc("DELETE /teachers/{id}", hl.DeleteTeacherByIdHandler)

	//---------------------STUDENTS----------------------------------

	mux.HandleFunc("GET /students", hl.GetStudentsHandler)
	mux.HandleFunc("POST /students", hl.PostStudentHandler)
	mux.HandleFunc("PATCH /students", hl.UpdateStudentsHandler)
	mux.HandleFunc("DELETE /students", hl.DeleteStudentsdHandler)

	mux.HandleFunc("GET /students/{id}", hl.GetStudentByIdHandler)
	mux.HandleFunc("PUT /students/{id}", hl.PutStudentByIdHandler)
	mux.HandleFunc("PATCH /students/{id}", hl.UpdateStudentByIdHandler)
	mux.HandleFunc("DELETE /students/{id}", hl.DeleteStudentByIdHandler)

	//----------------------EXECS-------------------------------------------

	mux.HandleFunc("/execs/", hl.ExecHandler)

	return mux
}
