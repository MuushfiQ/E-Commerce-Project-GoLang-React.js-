package middlewares

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func Loggers(next http.Handler) http.Handler {
	loggerExecutor := func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("I am the LOGGER ")
		start := time.Now()
		next.ServeHTTP(w, r)
		//time.Sleep(1 * time.Millisecond)
		//totalTime := time.Since(start)
		log.Println("LOGGER SESH !!! ",r.Method, r.URL.Path, time.Since(start).Nanoseconds())	
	}
	return http.HandlerFunc(loggerExecutor)
}
