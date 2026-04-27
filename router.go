package main

import "net/http"

func setupRouter() {
	http.HandleFunc("/tasks", Logger(Methods([]string{"get", "post"}, HandleTasks)))
	http.HandleFunc("/tasks/{id}", Logger(Methods([]string{"put", "delete"}, HandleTaskByID)))
}
