package middlewares

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func Extra(next http.Handler) http.Handler {
	loggerExecutor := func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("I am the EXTRA_____________")
		start := time.Now()
		next.ServeHTTP(w, r)
		//time.Sleep(1 * time.Millisecond)
		//totalTime := time.Since(start)
		log.Println("EXTRA ______________", r.Method, r.URL.Path, time.Since(start).Nanoseconds())
	}
	return http.HandlerFunc(loggerExecutor)
}
