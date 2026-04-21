# go-crud

API REST de CRUD de produtos escrita em Go puro (sem frameworks), pensada como estudo de boas práticas de mercado: arquitetura em camadas, testes em todos os níveis, logging estruturado e graceful shutdown.

## Stack

- **Go 1.22+** — usa o novo roteamento do `net/http` com padrões como `GET /products/{id}`
- **Apenas biblioteca padrão** — sem dependências externas
- **Repositório em memória** — fácil de trocar por Postgres/outro banco mais tarde, graças à interface `Repository`
- **`log/slog`** — logs em JSON estruturado

## Arquitetura

```
cmd/api/            # entrypoint: bootstrap, middlewares, graceful shutdown
internal/
  httpx/            # helpers HTTP compartilhados (JSON, WriteError)
  product/          # domínio "product"
    product.go      # tipos de domínio e erros sentinela
    handler.go      # camada HTTP (decode, rotas, mapeamento de erros)
    service.go      # regras de negócio e validação
    repository.go   # interface Repository + MemoryRepository
requests/curls.sh   # exemplos de chamadas com curl
```

Fluxo de uma requisição: **handler → service → repository**.
Cada camada depende da camada seguinte via interface, o que mantém os testes simples e isolados.

### Decisões importantes

- **Interface do lado consumidor:** `handler.go` declara uma interface `service` mínima com apenas os métodos que usa. Segue o idioma Go de interfaces pequenas definidas por quem consome.
- **`UpdateInput` usa ponteiros** (`*string`, `*int64`…) para diferenciar "campo omitido" de "campo zerado" no JSON — permite um PATCH parcial correto.
- **Erros sentinela + `errors.Is`:** `ErrNotFound`, `ErrInvalidInput`, `ErrAlreadyExists` são mapeados para status HTTP em um único lugar (`writeError`), evitando `switch` espalhado pelos handlers.
- **Graceful shutdown** com `context.WithTimeout` de 10s em resposta a `SIGINT`/`SIGTERM`.
- **Preço em centavos (`price_cents int64`)** — evita problemas de arredondamento de ponto flutuante.

## Como rodar

Requer Go 1.22 ou superior.

```bash
make run        # sobe o servidor em :8080
make build      # gera binário em bin/api
make test       # roda todos os testes
make test-v     # testes verbosos, com race detector e cobertura
make tidy       # go mod tidy
```

Variável de ambiente opcional:

| Variável    | Padrão   | Descrição                   |
|-------------|----------|-----------------------------|
| `HTTP_ADDR` | `:8080`  | endereço onde o servidor escuta |

## Endpoints

| Método  | Rota              | Descrição                             | Status de sucesso |
|---------|-------------------|---------------------------------------|-------------------|
| GET     | `/health`         | Health check                          | 200               |
| GET     | `/products`       | Lista todos os produtos               | 200               |
| POST    | `/products`       | Cria um produto                       | 201               |
| GET     | `/products/{id}`  | Busca um produto pelo id              | 200               |
| PATCH   | `/products/{id}`  | Atualiza parcialmente um produto      | 200               |
| DELETE  | `/products/{id}`  | Remove um produto                     | 204               |

### Corpo `Product`

```json
{
  "id": "c1a0b...",
  "name": "The Go Programming Language",
  "description": "Canonical Go book by Donovan & Kernighan",
  "price_cents": 5990,
  "stock": 25,
  "created_at": "2026-04-20T20:48:00Z",
  "updated_at": "2026-04-20T20:48:00Z"
}
```

### Mapeamento de erros

| Erro de domínio      | Status HTTP         |
|----------------------|---------------------|
| `ErrInvalidInput`    | 400 Bad Request     |
| `ErrNotFound`        | 404 Not Found       |
| `ErrAlreadyExists`   | 409 Conflict        |
| qualquer outro       | 500 Internal Server |

O corpo do erro segue o formato:

```json
{ "error": "mensagem descritiva" }
```

## Exemplos rápidos

```bash
# criar
curl -i -X POST http://localhost:8080/products \
  -H "Content-Type: application/json" \
  -d '{"name":"Livro","price_cents":4990,"stock":10}'

# listar
curl -i http://localhost:8080/products

# atualizar parcialmente (só o campo que muda)
curl -i -X PATCH http://localhost:8080/products/<id> \
  -H "Content-Type: application/json" \
  -d '{"price_cents": 3990}'

# deletar
curl -i -X DELETE http://localhost:8080/products/<id>
```

O arquivo `requests/curls.sh` contém exemplos completos, incluindo casos de erro.

## Testes

```bash
make test-v
```

Há testes em cada camada:

- `repository_test.go` — exercita o `MemoryRepository` de ponta a ponta
- `service_test.go` — valida regras de negócio com um repositório real
- `handler_test.go` — testa o HTTP com um fake do `service`, usando `httptest`

A flag `-race` no `test-v` ajuda a detectar data races no repositório em memória (`sync.RWMutex`).

## Próximos passos

- Trocar o `MemoryRepository` por uma implementação com Postgres (a interface `Repository` já está preparada)
- Adicionar middleware de autenticação
- Adicionar paginação em `GET /products`
- Observabilidade: métricas (Prometheus) e tracing (OpenTelemetry)
