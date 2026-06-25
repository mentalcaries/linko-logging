package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

func initializeLogger() (*log.Logger, error) {
	logFile := os.Getenv("LINKO_LOG_FILE")

	if logFile == "" {
		return log.New(os.Stderr, "", log.LstdFlags), nil
	}

	file, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %v", err)
	}
	multiWriter := io.MultiWriter(os.Stderr, file)

	return log.New(multiWriter, "", log.LstdFlags), nil
}

func requestLogger(logger *log.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r)
			logger.Printf("Served request: %s %s", r.Method, r.URL.Path)
		})
	}
}
