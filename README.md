# Movie Collection

API REST em Go para cadastrar, consultar, atualizar e remover diretores e filmes de uma colecao. O projeto usa PostgreSQL como banco de dados, `net/http` para a camada HTTP e uma arquitetura simples separada por dominio.

## Tecnologias

- Go 1.25.10 ou superior
- PostgreSQL 16
- Docker Compose
- Driver PostgreSQL `github.com/lib/pq`
- Leitura de variaveis de ambiente com `github.com/joho/godotenv`

## Estrutura do projeto

```text
.
├── cmd/main.go                         # Ponto de entrada da aplicacao
├── config/                             # Carregamento das variaveis de ambiente
├── database/                           # Conexao com PostgreSQL
├── docker-compose.yml                  # Banco PostgreSQL local
├── internal/
│   ├── director/                       # DTOs, models, repository, service e handler de diretores
│   ├── movie/                          # DTOs, models, repository, service e handler de filmes
│   └── web/                            # Servidor HTTP, rotas e middlewares
├── migration/                          # Scripts SQL de criacao e remocao das tabelas
└── test_http/                          # Requests HTTP para testar a API manualmente
```

## Variaveis de ambiente

A aplicacao carrega as configuracoes do banco a partir do arquivo `.env` na raiz do projeto.

Exemplo:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres123
DB_NAME=movie_collection
DB_SSL_MODE=disable
```

Todas essas variaveis sao obrigatorias. Se alguma estiver ausente, a aplicacao falha ao iniciar.

## Subindo o banco com Docker Compose

Suba o PostgreSQL:

```bash
docker compose up -d
```

Verifique os containers:

```bash
docker compose ps
```

O Compose cria um container chamado `movie`, exposto na porta `5432`, com:

- usuario: `postgres`
- senha: `postgres123`
- banco: `movie_collection`
- volume local: `./postgres_data`

Observacao: no `docker-compose.yml` atual, o healthcheck referencia o banco `bitcoin_data`, mas o banco configurado para a aplicacao e `movie_collection`. Por isso, o container pode aparecer como `unhealthy` no `docker compose ps` mesmo quando o PostgreSQL esta aceitando conexoes no banco correto.

Para parar o banco:

```bash
docker compose down
```

Para parar e remover tambem os dados locais, remova o diretorio `postgres_data` depois do `down`.

## Migrações do banco

O projeto possui scripts SQL em `migration/`, mas nao possui uma ferramenta automatica de migrations configurada no `go.mod`. Aplique os scripts manualmente.

Com o container PostgreSQL rodando:

```bash
docker exec -i movie psql -U postgres -d movie_collection < migration/001_create_directors_table.up.sql
docker exec -i movie psql -U postgres -d movie_collection < migration/002_create_movies_table.up.sql
```

Para desfazer as tabelas, execute na ordem inversa por causa da chave estrangeira de `movies` para `directors`:

```bash
docker exec -i movie psql -U postgres -d movie_collection < migration/002_create_movies_table.down.sql
docker exec -i movie psql -U postgres -d movie_collection < migration/001_create_directors_table.down.sql
```

## Rodando a aplicação

Depois de subir o PostgreSQL e aplicar as migrations, execute:

```bash
go run cmd/main.go
```

A API sobe em:

```text
http://localhost:8080
```

Health check:

```bash
curl http://localhost:8080/health
```

Resposta esperada:

```json
{"status":"ok"}
```

## Testes

Execute os testes dos pacotes da aplicacao com:

```bash
go test ./cmd ./config ./database ./internal/...
```

Esse comando evita o diretorio `postgres_data`, que e criado pelo Docker Compose e pode ficar sem permissao de leitura para o usuario local.

Se `postgres_data` nao existir ou estiver acessivel para o usuario, tambem e possivel usar:

```bash
go test ./...
```

## Endpoints

### Health

| Metodo | Rota      | Descricao                    |
| ------ | --------- | ---------------------------- |
| GET    | `/health` | Verifica se a API esta ativa |

### Diretores

| Metodo | Rota                       | Descricao                         |
| ------ | -------------------------- | --------------------------------- |
| POST   | `/directors`               | Cria um diretor                   |
| GET    | `/directors`               | Lista todos os diretores          |
| GET    | `/directors/{id}`          | Busca um diretor pelo ID          |
| PUT    | `/directors/{id}`          | Atualiza um diretor               |
| DELETE | `/directors/{id}`          | Remove um diretor                 |
| GET    | `/directors/{id}/movies`   | Lista filmes vinculados ao diretor |

Payload para criar ou atualizar diretor:

```json
{
  "name": "Christopher Nolan"
}
```

Regras:

- `name` e obrigatorio.
- `name` deve ter entre 3 e 50 caracteres.
- Nao e permitido cadastrar dois diretores com o mesmo nome, ignorando maiusculas e minusculas.
- Um diretor com filmes vinculados nao pode ser removido.

### Filmes

| Metodo | Rota           | Descricao                      |
| ------ | -------------- | ------------------------------ |
| POST   | `/movies`      | Cria um filme                  |
| GET    | `/movies`      | Lista filmes                   |
| GET    | `/movies/{id}` | Busca um filme pelo ID         |
| PUT    | `/movies/{id}` | Atualiza um filme              |
| DELETE | `/movies/{id}` | Remove um filme                |

Payload para criar ou atualizar filme:

```json
{
  "title": "Inception",
  "description": "A thief who steals corporate secrets through dream-sharing technology.",
  "releaseYear": 2010,
  "genre": "Science Fiction",
  "directorId": 1
}
```

Filtros disponiveis em `GET /movies`:

```text
GET /movies?title=inception
GET /movies?genre=science
GET /movies?releaseYear=2010
GET /movies?title=inception&genre=science&releaseYear=2010
```

Regras:

- `title` e obrigatorio.
- `genre` e obrigatorio.
- `releaseYear` deve ser maior que zero e nao pode ser maior que o ano atual.
- `directorId` deve apontar para um diretor existente.
- `description` deve ter no maximo 255 caracteres.
- Nao e permitido cadastrar dois filmes com o mesmo titulo, ano de lancamento e diretor, ignorando maiusculas e minusculas no titulo.

## Exemplos com curl

Criar diretor:

```bash
curl -X POST http://localhost:8080/directors \
  -H "Content-Type: application/json" \
  -d '{"name":"Christopher Nolan"}'
```

Criar filme:

```bash
curl -X POST http://localhost:8080/movies \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Inception",
    "description": "A thief who steals corporate secrets through dream-sharing technology.",
    "releaseYear": 2010,
    "genre": "Science Fiction",
    "directorId": 1
  }'
```

Listar filmes:

```bash
curl http://localhost:8080/movies
```

Buscar filmes por genero:

```bash
curl "http://localhost:8080/movies?genre=science"
```

Atualizar filme:

```bash
curl -X PUT http://localhost:8080/movies/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Inception",
    "description": "Updated description for Inception.",
    "releaseYear": 2010,
    "genre": "Sci-Fi",
    "directorId": 1
  }'
```

Remover filme:

```bash
curl -X DELETE http://localhost:8080/movies/1
```

## Testes manuais com arquivos HTTP

O diretorio `test_http/` possui arquivos `.http` para executar requests manualmente em extensoes como REST Client do VS Code, IntelliJ HTTP Client ou ferramentas compativeis.

Arquivos principais:

- `test_http/director/create.http`
- `test_http/director/get_by_id.http`
- `test_http/director/get_movie_by_director_id.http`
- `test_http/director/put.http`
- `test_http/director/delete.http`
- `test_http/movie/create.http`
- `test_http/movie/get_all.http`
- `test_http/movie/put.http`
- `test_http/movie/delete.http`
- `test_http/movie_collection_requests.http`

## Status HTTP e erros

A API retorna JSON nas respostas.

Exemplo de erro:

```json
{
  "error": "director not found"
}
```

Principais status:

- `200 OK`: consulta realizada com sucesso.
- `201 Created`: recurso criado com sucesso.
- `204 No Content`: atualizacao ou remocao realizada com sucesso.
- `400 Bad Request`: corpo invalido, ID invalido ou falha de validacao.
- `404 Not Found`: diretor ou filme nao encontrado.
- `409 Conflict`: recurso duplicado ou tentativa de remover diretor com filmes vinculados.
- `500 Internal Server Error`: erro inesperado.

## Modelo de dados

### `directors`

| Campo      | Tipo      | Descricao                    |
| ---------- | --------- | ---------------------------- |
| id         | BIGINT    | Chave primaria               |
| name       | VARCHAR   | Nome unico do diretor        |
| created_at | TIMESTAMP | Data de criacao              |
| updated_at | TIMESTAMP | Data de atualizacao          |

### `movies`

| Campo        | Tipo      | Descricao                         |
| ------------ | --------- | --------------------------------- |
| id           | BIGINT    | Chave primaria                    |
| title        | VARCHAR   | Titulo do filme                   |
| description  | VARCHAR   | Descricao com ate 255 caracteres  |
| release_year | INTEGER   | Ano de lancamento                 |
| genre        | VARCHAR   | Genero do filme                   |
| director_id  | BIGINT    | Chave estrangeira para directors  |
| created_at   | TIMESTAMP | Data de criacao                   |
| updated_at   | TIMESTAMP | Data de atualizacao               |

## Fluxo completo para rodar localmente

```bash
docker compose up -d

docker exec -i movie psql -U postgres -d movie_collection < migration/001_create_directors_table.up.sql
docker exec -i movie psql -U postgres -d movie_collection < migration/002_create_movies_table.up.sql

go test ./cmd ./config ./database ./internal/...

go run cmd/main.go
```
