package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	setupRouter()
	fmt.Println("Servidor rodando em http://localhost:8080")
	fmt.Println("Métodos:")
	fmt.Println("GET / POST → /tasks")
	fmt.Println("PUT / DELETE → /tasks/{id}")
	fmt.Println("----------------------------------------")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
