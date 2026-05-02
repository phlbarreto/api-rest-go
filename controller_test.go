package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func makeRequest(method, path string, body io.Reader) *http.Response {
	req := httptest.NewRequest(method, path, body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux := http.NewServeMux()
	mux.HandleFunc("/tasks", Methods([]string{"GET", "POST"}, HandleTasks))
	mux.HandleFunc("/tasks/{id}", Methods([]string{"PUT", "DELETE"}, HandleTaskByID))
	mux.ServeHTTP(w, req)
	return w.Result()
}

func resetState(insert bool) {
	Tasks = []Task{}
	if insert {
		Tasks = append(Tasks, Task{ID: 1, Titulo: "Estudar Go", Concluida: false})
	}
}

func TestGetTasksVazio(t *testing.T) {
	resetState(false)
	resp := makeRequest("GET", "/tasks", nil)
	if resp.StatusCode != http.StatusOK {
		t.Errorf("esperado 200, obteve %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	bodyMessage := string(body)
	expectedMessage := "Nenhuma tarefa encontrada :("
	if bodyMessage != expectedMessage {
		t.Errorf("esperado %s, recebido %s", expectedMessage, bodyMessage)
	}
}

func TestPostTasksComBody(t *testing.T) {
	resetState(false)
	body := strings.NewReader(`{"titulo": "Estudar Go"}`)
	resp := makeRequest("POST", "/tasks", body)

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("esperado 201, recebido %d", resp.StatusCode)
	}
	respBody, _ := io.ReadAll(resp.Body)
	message := "Tarefa 1 criada com sucesso!"
	bodyMessage := string(respBody)
	if bodyMessage != message {
		t.Errorf("esperado: %s, recebido: %s", message, bodyMessage)
	}

	if len(Tasks) != 1 {
		t.Errorf("esperado uma task no banco, porem existem %d", len(Tasks))
	}

	if Tasks[0].Titulo != "Estudar Go" {
		t.Errorf("esperado 'Estudar Go', recebido '%s'", Tasks[0].Titulo)
	}
}

func TestGetTasksComUmaTask(t *testing.T) {
	resetState(true)
	resp := makeRequest("GET", "/tasks", nil)
	if resp.StatusCode != http.StatusOK {
		t.Errorf("esperado 200, obteve %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	var result []Task
	json.Unmarshal(body, &result)
	if len(result) != 1 {
		t.Errorf("esperado '1' e obteve '%d'", len(result))
	}

	if result[0] != Tasks[0] {
		t.Errorf("esperado %v, recebido %v", Tasks[0], result[0])
	}
}

func TestPostTasksTituloInvalido(t *testing.T) {
	resetState(false)
	body := strings.NewReader(`{"titulo": ""}`)
	resp := makeRequest("POST", "/tasks", body)

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("esperado 400, recebido %d", resp.StatusCode)
	}
	rawBody, _ := io.ReadAll(resp.Body)
	var respBody map[string]string
	json.Unmarshal(rawBody, &respBody)

	if respBody["error"] != "Campo título não enviado." && respBody["action"] != "Envie 'titulo' no corpo da requisição." {
		t.Errorf("Mensagens de erro não coincidem com o esperado.")
	}
}

func TestPostTasksSemBody(t *testing.T) {
	resetState(false)
	resp := makeRequest("POST", "/tasks", nil)
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("esperado 400, recebido %d", resp.StatusCode)
	}
	rawBody, _ := io.ReadAll(resp.Body)
	var respBody map[string]string
	json.Unmarshal(rawBody, &respBody)

	if respBody["error"] != "Campo título não enviado." && respBody["action"] != "Envie 'titulo' no corpo da requisição." {
		t.Errorf("Mensagens de erro não coincidem com o esperado.")
	}
}

func TestPutTaskIdExistente(t *testing.T) {
	resetState(true)
	body := strings.NewReader(`{"concluida": true}`)
	resp := makeRequest("PUT", "/tasks/1", body)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("esperado 200, recebido %d", resp.StatusCode)
	}

	rawBody, _ := io.ReadAll(resp.Body)

	respBody := string(rawBody)
	expectedMessage := "Tarefa 1 atualizada com sucesso!"
	if respBody != expectedMessage {
		t.Errorf("esperado '%s', recebido '%s'", expectedMessage, respBody)
	}

	if !Tasks[0].Concluida {
		t.Errorf("esperado 'true', recebido '%v'", Tasks[0].Concluida)
	}
}

func TestPutTaskIdInvalido(t *testing.T) {
	resetState(false)
	resp := makeRequest("PUT", "/tasks/1a", nil)

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("esperado 400, recebido %d", resp.StatusCode)
	}

	rawBody, _ := io.ReadAll(resp.Body)
	var respBody map[string]string
	json.Unmarshal(rawBody, &respBody)

	if respBody["error"] != "ID no formato inválido" || respBody["action"] != "ID deve ser um número inteiro. Ex: 125" {
		t.Errorf("mensagem de erro diferente do esperado: %#v", respBody)
	}
}

func TestPutTaskIdInexistente(t *testing.T) {
	resetState(false)
	body := strings.NewReader(`{"concluida": true}`)
	resp := makeRequest("PUT", "/tasks/10", body)

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("esperado 404, recebido %d", resp.StatusCode)
	}

	rawBody, _ := io.ReadAll(resp.Body)

	respBody := string(rawBody)
	expectedMessage := "Não foi encontrada nenhuma tarefa com o id 10."
	if respBody != expectedMessage {
		t.Errorf("esperado '%s', recebido '%s'", expectedMessage, respBody)
	}
}

func TestDeleteTaskIdExistente(t *testing.T) {
	resetState(true)
	resp := makeRequest("DELETE", "/tasks/1", nil)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("esperado 200, recebido %d", resp.StatusCode)
	}

	rawBody, _ := io.ReadAll(resp.Body)

	respBody := string(rawBody)
	expectedMessage := "Tarefa 1 deletada com sucesso!"
	if respBody != expectedMessage {
		t.Errorf("esperado '%s', recebido '%s'", expectedMessage, respBody)
	}
}

func TestDeleteTaskIdInvalido(t *testing.T) {
	resetState(false)
	resp := makeRequest("DELETE", "/tasks/1a", nil)

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("esperado 400, recebido %d", resp.StatusCode)
	}

	rawBody, _ := io.ReadAll(resp.Body)
	var respBody map[string]string
	json.Unmarshal(rawBody, &respBody)

	if respBody["error"] != "ID no formato inválido" || respBody["action"] != "ID deve ser um número inteiro. Ex: 125" {
		t.Errorf("mensagem de erro diferente do esperado: %#v", respBody)
	}
}

func TestDeleteTaskIdInexistente(t *testing.T) {
	resetState(false)
	resp := makeRequest("DELETE", "/tasks/10", nil)

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("esperado 404, recebido %d", resp.StatusCode)
	}

	rawBody, _ := io.ReadAll(resp.Body)

	respBody := string(rawBody)
	expectedMessage := "Não foi encontrada nenhuma tarefa com o id 10."
	if respBody != expectedMessage {
		t.Errorf("esperado '%s', recebido '%s'", expectedMessage, respBody)
	}
}

func TestMethodNotAllowedHandleTask(t *testing.T) {
	resetState(false)
	resp := makeRequest("PUT", "/tasks", nil)

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("esperado 405, recebido %d", resp.StatusCode)
	}

	respBody, _ := io.ReadAll(resp.Body)
	respMessage := string(respBody)
	expectedMessage := "Método não permitido! Use 'GET' ou 'POST' apenas."
	if respMessage != expectedMessage {
		t.Errorf("esperado '%s', recebido '%s'", expectedMessage, respMessage)
	}
}

func TestMethodNotAllowedHandleTaskById(t *testing.T) {
	resetState(false)
	resp := makeRequest("PATCH", "/tasks/1", nil)

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("esperado 405, recebido %d", resp.StatusCode)
	}

	respBody, _ := io.ReadAll(resp.Body)
	respMessage := string(respBody)
	expectedMessage := "Método não permitido! Use 'PUT' ou 'DELETE' apenas."
	if respMessage != expectedMessage {
		t.Errorf("esperado '%s', recebido '%s'", expectedMessage, respMessage)
	}
}
