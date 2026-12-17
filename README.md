# Gobid

Gobid é uma API em Go para leilões online. Usuários podem criar uma conta, cadastrar produtos para leilão e acompanhar lances em tempo real por WebSocket.

## Funcionalidades

- Cadastro, login e logout de usuários com sessões armazenadas no PostgreSQL.
- Criação de leilões com preço inicial e data de encerramento.
- Acompanhamento de leilões e envio de lances em tempo real via WebSocket.
- Proteção CSRF para requisições HTTP.

## Tecnologias

- Go 1.26.5
- PostgreSQL 17
- Docker e Docker Compose
- Chi, pgx, SCS e Gorilla WebSocket/CSRF

## Executar com Docker Compose

Requisitos: Docker e Docker Compose.

1. Se ainda não tiver um arquivo `.env`, crie-o a partir do exemplo:

   ```sh
   cp .env.example .env
   ```

2. No `.env`, configure as credenciais do PostgreSQL e defina um valor secreto e exclusivo para `GOBID_CSRF_KEY`. Não use os valores de exemplo em produção.
3. Inicie a aplicação:

   ```sh
   docker compose up --build
   ```

A API ficará disponível em `http://localhost:8080` por padrão. Para alterar a porta publicada, defina `GOBID_APP_PORT` no `.env`. As migrações do banco são executadas na inicialização do contêiner da aplicação. Para encerrar, use `Ctrl+C`. O comando `docker compose down -v` também remove o volume e apaga os dados do banco.

## Configuração

| Variável | Descrição |
| --- | --- |
| `GOBID_APP_PORT` | Porta HTTP da aplicação (padrão: `8080`). |
| `GOBID_DATABASE_USER` | Usuário do PostgreSQL. |
| `GOBID_DATABASE_PASSWORD` | Senha do PostgreSQL. |
| `GOBID_DATABASE_NAME` | Nome do banco de dados. |
| `GOBID_DATABASE_HOST` | Host do PostgreSQL. No Compose, a aplicação usa o serviço `db`. |
| `GOBID_DATABASE_PORT` | Porta do PostgreSQL (padrão: `5432`). |
| `GOBID_CSRF_KEY` | Chave secreta usada para proteção CSRF. |
| `GOBID_ENV` | Defina como `production` para habilitar cookies CSRF seguros em HTTPS. |

## API

As rotas HTTP usam o prefixo `/api/v1`. As requisições e respostas HTTP usam JSON.

| Método | Rota | Acesso | Descrição |
| --- | --- | --- | --- |
| `GET` | `/api/v1/csrftoken` | Público | Obtém um token CSRF. |
| `POST` | `/api/v1/users/signup` | Público | Cria uma conta. |
| `POST` | `/api/v1/users/login` | Público | Inicia uma sessão. |
| `POST` | `/api/v1/users/logout` | Autenticado | Encerra a sessão. |
| `POST` | `/api/v1/products/` | Autenticado | Cria um leilão. |
| `GET` | `/api/v1/products/ws/subscribe/{product_id}` | Autenticado | Conecta ao leilão por WebSocket. |

Para operações protegidas, primeiro obtenha o token CSRF e preserve o cookie recebido. Envie o token no cabeçalho `X-CSRF-Token` e mantenha os cookies da sessão nas requisições seguintes. O login cria a sessão autenticada.

### Criar usuário

`POST /api/v1/users/signup`

```json
{
  "user_name": "ana",
  "email": "ana@example.com",
  "password": "senha-segura",
  "bio": "Descrição com pelo menos dez caracteres."
}
```

O nome de usuário e o e-mail devem ser únicos; a senha deve ter no mínimo 8 caracteres e a bio deve ter entre 10 e 255 caracteres.

### Criar leilão

`POST /api/v1/products/`

```json
{
  "product_name": "Bicicleta",
  "description": "Bicicleta usada em bom estado.",
  "base_price_in_cents": 25000,
  "auction_end": "2027-01-15T20:00:00Z"
}
```

O preço é informado em centavos e o encerramento precisa estar a pelo menos duas horas no futuro. O vendedor é associado ao usuário autenticado.

### WebSocket de lances

Conecte-se a `/api/v1/products/ws/subscribe/{product_id}` com a sessão autenticada. Envie mensagens JSON para dar lances; `kind: 0` representa `PlaceBid` e `amount` é o valor em centavos:

```json
{
  "kind": 0,
  "amount": 30000
}
```

O servidor responde com mensagens JSON. Os valores de `kind` são `1` para lance aceito, `2` para lance abaixo do valor exigido, `3` para novo lance de outro participante, `4` para leilão encerrado e `5` para JSON inválido.

## Estrutura do projeto

```text
cmd/
  api/                 Inicialização do servidor HTTP
  terndotenv/          Execução das migrações
internal/
  api/                 Rotas, handlers e autenticação
  services/            Regras de negócio e salas de leilão
  store/pgstore/       Acesso ao PostgreSQL e migrações
  usecase/             Validação das requisições
scripts/               Inicialização da aplicação no contêiner
```
