# API REST GO

## API REST para controle de tarefas - Estudo da linguagem Go

100% de cobertuda de testes automatizados

---
### Endpoints:

#### GET /tasks

 Este endpoint retorna a listagem de tarefas.

##### Parametros:
 Nenhum

#### Respostas:

- 200 OK!

Caso aconteça essa resposta, você irá receber a listagem de todas as tarefas.

##### exemplo de resposta:

```json
[
  {
    "id": 1,
    "titulo": "Estudar GO",
    "concluida": true
  }
  {
    "id": 2,
    "titulo": "Fazer exercícios",
    "concluida": false
  }
  {
    "id": 3,
    "titulo": "Beber agua",
    "concluida": true
  }
]
```

Caso não exista tarefas, receberá a seguinte mensagem:

```txt
    Nenhuma tarefa encontrada :(
```

---
#### POST /tasks

 Este endpoint cria uma nova tarefa.

##### Parametros:

 titulo: titulo da tarefa

 ##### exemplo de parametro:

 ```json
 {
    "titulo": "Cortar o cabelo"
 }
 ```

#### Respostas:

- 201 Created

Caso aconteça essa resposta, você irá receber a mensagem de confirmação de que a tarefa foi criada.

##### exemplo de resposta:

```txt
    Tarefa 1 criada com sucesso!
```

- 400 Bad Request

Caso essa resposta aconteça, significa que o parâmetro 'titulo' não foi enviado.

##### exemplo de resposta:

```json
{
  "error": "Campo título não enviado.",
  "action": "Envie 'titulo' no corpo da requisição."
}
```
---
#### PUT /tasks/:id

 Este endpoint atualiza uma tarefa existente.

##### Parametros:

 id: id da tarefa

 titulo: titulo da tarefa

 concluida: status da tarefa

 ##### exemplo de parametro:

 ```json
 // id deve ser enviado na url: .../tasks/1
 {
    "titulo": "Cortar o cabelo",
    "concluida": true
 }
 ```
#### Respostas:

- 200 OK!

Caso aconteça essa resposta, significa que a tarefa foi atualizada.

##### exemplo de resposta:

```txt
    Tarefa 1 atualizada com sucesso!
```

- 400 Bad Request

Caso essa resposta aconteça, significa que não foram enviados ou foram enviados incorretamente os parâmetros exigidos.

##### exemplo de resposta - corpo inválido:

```json
{
  "error": "Nenhum campo enviado.",
  "action": "Envie 'titulo' ou 'concluida' no corpo da requisição para atualizar a tarefa."
}
```

##### exemplo de resposta - ID inválido:

```json
{
  "error": "ID no formato inválido.",
  "action": "ID deve ser um número inteiro. Ex: 125"
}
```
---
#### DELETE /tasks/:id

 Este endpoint deleta uma tarefa existente.

##### Parametros:

 id: id da tarefa (deve ser enviado na url)

#### Respostas:

- 200 OK!

Caso aconteça essa resposta, significa que a tarefa foi deletada.

##### exemplo de resposta:

```txt
    Tarefa 1 deletada com sucesso!
```

- 400 Bad Request

Caso aconteça essa resposta, significa que não foi enviado corretamente o Id.

##### exemplo de resposta: 

```json
{
  "error": "ID no formato inválido",
  "action": "ID deve ser um número inteiro. Ex: 125"
}
```
---
Como usar:

Clone o repositório:

```bash
git clone https://github.com/phlbarreto/api-rest-go.git
cd api-rest-go
```
E execute:

```bash
go run .
```

---

Para fazer o build em um binário executável:

```bash
go build -o api-task.exe .
```