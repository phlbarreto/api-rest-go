package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

func HandleTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	reqMethod := r.Method
	if reqMethod == "GET" {
		if len(Tasks) == 0 {
			w.Write([]byte("Nenhuma tarefa encontrada :("))
			return
		}
		json.NewEncoder(w).Encode(Tasks)
		return
	}

	if reqMethod == "POST" {

		var task Task
		json.NewDecoder(r.Body).Decode(&task)
		defer r.Body.Close()

		if task.Titulo == "" || strings.TrimSpace(task.Titulo) == "" {
			errorMessage := []byte(`{"error": "Campo título não enviado.","action": "Envie 'titulo' no corpo da requisição."}`)
			w.WriteHeader(http.StatusBadRequest)
			w.Write(errorMessage)
			return
		}

		task.ID = CreateTaskId(Tasks)
		task.Concluida = false
		Tasks = append(Tasks, task)
		w.WriteHeader(http.StatusCreated)
		success := fmt.Sprintf("Tarefa %v criada com sucesso!", task.ID)
		w.Write([]byte(success))
		return
	}
}

func HandleTaskByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	reqMethod := r.Method
	params := r.PathValue("id")
	id, err := strconv.Atoi(params)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error": "ID no formato inválido", "action": "ID deve ser um número inteiro. Ex: 125"}`))
		return
	}

	var index int
	found := false
	for i, t := range Tasks {
		if t.ID == id {
			index = i
			found = true
		}
	}

	if !found {
		w.WriteHeader(http.StatusNotFound)
		message := fmt.Sprintf("Não foi encontrada nenhuma tarefa com o id %v.", id)
		w.Write([]byte(message))
		return
	}

	if reqMethod == "PUT" {
		var body Task
		json.NewDecoder(r.Body).Decode(&body)

		if !body.Concluida && (body.Titulo == "" || strings.TrimSpace(body.Titulo) == "") {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error": "Nenhum campo enviado.", "action": "Envie 'titulo' ou 'concluida' no corpo da requisição para atualizar a tarefa."}`))
			return
		}

		if strings.TrimSpace(body.Titulo) != "" {
			Tasks[index].Titulo = body.Titulo
		}

		if body.Concluida {
			Tasks[index].Concluida = body.Concluida
		}
		success := fmt.Sprintf("Tarefa %v atualizada com sucesso!", Tasks[index].ID)
		w.Write([]byte(success))
		return
	}

	if reqMethod == "DELETE" {
		Tasks = append(Tasks[:index], Tasks[index+1:]...)
		success := fmt.Sprintf("Tarefa %v deletada com sucesso!", id)
		w.Write([]byte(success))
	}
}
