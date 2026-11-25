package middlewares

import (
	"fmt"
	"net/http"
	"time"
)

func ReponseTimeMiddleware(next http.Handler) http.Handler {
	fmt.Println("ResponseTime begins ...")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("ResponseTime returned ...")
		start := time.Now()

		//create a custom ResponseWriter to capture status code
		wrappedWriter := &ResponseWriter{ResponseWriter: w, status: http.StatusOK}

		//calculate the duration
		duration := time.Since(start)
		wrappedWriter.Header().Set("X-Response-Time", duration.String())

		next.ServeHTTP(wrappedWriter, r)

		//Log the request details
		duration = time.Since(start)
		fmt.Printf("Method: %s, URL: %s, Status: %d, Duration:%v \n", r.Method, r.URL, wrappedWriter.status, duration)
		fmt.Println("ResponseTime ends ...")
	})
}

// responseWrite
type ResponseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *ResponseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}
