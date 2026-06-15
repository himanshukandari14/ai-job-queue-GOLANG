package middleware

import (
	"fmt"
	"net/http"
	"time"
)

func Logger(next http.Handler) http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start:=time.Now()
		
		fmt.Println("strated:", r.Method, r.URL.Path)
		next.ServeHTTP(w,r)

		fmt.Println("Finished", time.Since(start))
	})
}