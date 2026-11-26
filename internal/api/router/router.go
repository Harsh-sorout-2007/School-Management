package router

import (
	"net/http"
	hl "restapi/internal/api/handlers"
)

func Router() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/", hl.RootHandler)

	mux.HandleFunc("/teachers/", hl.TeacherHandler)

	mux.HandleFunc("/students/", hl.StudentHandler)

	mux.HandleFunc("/execs/", hl.ExecHandler)

	return mux
}
