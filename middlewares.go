package main

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

func Methods(methods []string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		for _, m := range methods {
			if strings.EqualFold(m, r.Method) {
				next(w, r)
				return
			}
		}
		methodNotAllowed(w, methods)
	}
}

func methodNotAllowed(w http.ResponseWriter, methods []string) {
	var allowedMethods string
	if len(methods) == 1 {
		allowedMethods = "'" + strings.ToUpper(methods[0]) + "'"
	} else {
		for i, m := range methods {
			method := strings.ToUpper(m)
			if i == 0 {
				allowedMethods = "'" + method
				continue
			}
			if i+1 == len(methods) {
				allowedMethods += "' ou '" + method + "'"
				continue
			}
			allowedMethods += "', '" + method
		}
	}
	message := "Método não permitido! Use " + allowedMethods + " apenas."
	w.WriteHeader(http.StatusMethodNotAllowed)
	w.Write([]byte(message))
}

func Logger(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		fmt.Printf("[%s] '%s' ", r.Method, r.URL.Path)
		next(w, r)
		fmt.Printf("→ %vms\n", time.Since(start).Milliseconds())
	}
}
