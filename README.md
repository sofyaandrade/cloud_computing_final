# Plataforma de Treinos Online - Trabalho Final Cloud Computing

API REST desenvolvida em Golang para o trabalho final da disciplina de Cloud Computing. O projeto representa uma plataforma de treinos online, com dados simulados de treinos armazenados em arquivo JSON externo.

## Tema

Plataforma de Treinos e Exercícios Online.

## Tecnologias utilizadas

- Golang
- Biblioteca padrão `net/http`
- Testes unitários com pacote `testing`
- Docker
- GitHub Actions

## Como executar localmente sem container

Pré-requisitos:

- Go 1.22 ou superior instalado

Passos:

```bash
git clone https://github.com/sofyaandrade/cloud_computing_final.git
cd cloud_computing_final
go run ./api
```

ou 

```bash
git clone https://github.com/sofyaandrade/cloud_computing_final.git
cd cloud_computing_final/api
go run main.go
```

A API ficará disponível em:

```text
http://localhost:8080
```

## Como executar os testes

```bash
go test ./... -v
```

## Como executar com Docker

Gerar a imagem:

```bash
docker build -t plataforma-treinos-cloud .
```

Executar o container:

```bash
docker run -p 8080:8080 plataforma-treinos-cloud
```

Testar a API:

```bash
curl http://localhost:8080/status
curl http://localhost:8080/treinos
curl http://localhost:8080/treino/1
```

## Estrutura do projeto

- `api/`: código da API, testes e arquivo JSON com os dados.
- `.github/workflows/`: configuração do GitHub Actions.
- `Dockerfile`: arquivo para executar a aplicação em container.
- `README.md`: instruções do projeto.