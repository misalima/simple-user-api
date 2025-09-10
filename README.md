# 📦 Simple User API (Go + Arquitetura Hexagonal)

API simples em **Go** utilizando o framework [Echo](https://echo.labstack.com/) e organizada segundo os princípios da **Arquitetura Hexagonal (Ports and Adapters)**.  
O objetivo é mostrar como estruturar um projeto desacoplado e fácil de manter.

---

## 🚀 Tecnologias
- Go  
- Echo (servidor HTTP)  
- PostgreSQL (via Docker Compose)  
- Docker & Docker Compose  

---

## 🖥️ Pré-requisitos

Antes de rodar o projeto, instale em sua máquina:
- [Go](https://golang.org/doc/install) (versão 1.20 ou superior)
- [Docker](https://docs.docker.com/get-docker/)
- [Docker Compose](https://docs.docker.com/compose/install/) (normalmente já incluso no Docker Desktop)

---

## 🔧 Como rodar

Clone o projeto:
```bash
git clone https://github.com/seuusuario/simple-user-api.git
cd simple-user-api
```

Baixe as dependências:
```bash
go mod tidy
```

Suba o banco de dados (Postgres):
```bash
docker-compose up -d
```

Inicie a aplicação:
```bash
go run cmd/app/main.go
```

API disponível em:

```
http://localhost:8080
```

---

## 🌐 Endpoints

### ➕ Criar usuário
```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"João da Silva","email":"joao@email.com"}'
```

### 🔍 Buscar usuário por ID
```bash
curl -X GET http://localhost:8080/users/1
```

### 📋 Listar todos os usuários
```bash
curl -X GET http://localhost:8080/users
```

### ✏️ Atualizar usuário
```bash
curl -X PUT http://localhost:8080/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"João Atualizado","email":"joao.novo@email.com"}'
```

### ❌ Deletar usuário
```bash
curl -X DELETE http://localhost:8080/users/1
```

---

## 🧑‍💻 Fluxo de Teste Rápido
1. Criar um usuário (POST /users)
2. Ver usuários cadastrados (GET /users)
3. Buscar por ID (GET /users/{id})
4. Atualizar (PUT /users/{id})
5. Deletar (DELETE /users/{id})

---
