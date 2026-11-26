package handlers

import "net/http"

func StudentHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello Students Route"))
}
