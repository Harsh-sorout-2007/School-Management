package router

import (
	"net/http"
)

func Router() *http.ServeMux {

	tRouter := teachersRouter()
	sRouter := studentsRouter()
	eRouter:=execsRouter()

	tRouter.Handle("/", sRouter)
	sRouter.Handle("/",eRouter)
	return tRouter
}
