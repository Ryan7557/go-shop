# 🛍️ Go Shop

**Go Shop** is a full-featured e-commerce backend built with Go. It exposes both REST and GraphQL APIs and includes JWT authentication, PostgreSQL persistence, product and cart management, order creation, file uploads, AWS S3/SQS integration, and email notifications.

## ✨ Features

- 🔐 **JWT authentication** — registration, login, refresh tokens, logout, and profile updates
- 🛒 **Shopping experience** — categories, products, cart items, and orders
- 🧑‍💼 **Role-based access** — administrator-only category and product operations
- 🕸️ **Dual API support** — REST endpoints and a gqlgen GraphQL API
- 🖼️ **Flexible uploads** — store product images locally or in Amazon S3/LocalStack
- 📬 **Event notifications** — publish SQS events and send emails through a separate notifier service
- 📦 **Database migrations** — versioned PostgreSQL schema migrations
- 📚 **API documentation** — Swagger/RapiDoc and GraphQL Playground
- 🐳 **Docker support** — run the complete local stack with Docker Compose

## 🧰 Technology Stack

| Area | Technology |
|---|---|
| Language | Go |
| HTTP framework | Gin |
| GraphQL | gqlgen |
| Database | PostgreSQL with GORM |
| Authentication | JWT |
| API docs | Swagger / RapiDoc |
| File storage | Local filesystem or AWS S3 |
| Events | Amazon SQS with Watermill |
| Local AWS | LocalStack |
| Email testing | Mailpit |
| Containers | Docker and Docker Compose |

## 📁 Project Structure

```text
go-shop/
├── cmd/
│   ├── api/          # Main API server
│   └── notifier/     # SQS notification subscriber
├── db/migrations/    # PostgreSQL database migrations
├── docker/           # Docker and LocalStack configuration
├── docs/             # Generated REST API documentation
├── graph/
│   ├── resolver/     # GraphQL resolver implementations
│   ├── schema/       # GraphQL schema and inputs
│   └── generated.go  # gqlgen generated code
└── internal/
    ├── config/       # Environment configuration
    ├── database/     # PostgreSQL connection
    ├── events/       # SQS event publishing
    ├── models/       # GORM models
    ├── notifications/ # Email notification handlers
    ├── providers/    # Local, S3, and AWS providers
    ├── server/       # HTTP routes and middleware
    └── services/     # Application business logic
```

## 🚀 Quick Start with Docker

The easiest way to run the complete application is with Docker Compose.

### Prerequisites

- Docker
- Docker Compose

### Start all services

From the repository root:

```bash
docker compose -f docker/docker-compose.yml up -d --build
```

This starts:

- 🗄️ PostgreSQL on port `5432`
- 🚀 API server on port `8080`
- 📬 Mailpit UI on port `8025`
- ☁️ LocalStack S3/SQS on port `4566`
- 🌐 Optional uploads CDN on port `8081`
- 📮 Notification subscriber

### Stop all services

```bash
docker compose -f docker/docker-compose.yml down
```

To remove volumes and all local database, email, and LocalStack data:

```bash
docker compose -f docker/docker-compose.yml down -v
```

## 💻 Run Locally

### Prerequisites

- Go `1.27.3` or newer
- PostgreSQL
- Optional: LocalStack for S3/SQS
- Optional: Mailpit for local email testing

### 1. Create the environment file

```bash
cp .env-example .env
```

Update the values as needed. The application loads `.env` automatically.

### 2. Start PostgreSQL and supporting services

You can run only the infrastructure services:

```bash
docker compose -f docker/docker-compose.yml up -d postgres localstack mailpit
```

### 3. Apply migrations

If the migration CLI is installed:

```bash
make migrate-up
```

### 4. Run the API

```bash
make run
```

Or:

```bash
go run ./cmd/api
```

The API is available at `http://localhost:8080`.

### 5. Run the notifier

In another terminal:

```bash
go run ./cmd/notifier
```

## ⚙️ Configuration

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | API server port |
| `GIN_MODE` | `debug` | Gin mode, such as `debug` or `release` |
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_USER` | `postgres` | PostgreSQL username |
| `DB_PASSWORD` | `password` | PostgreSQL password |
| `DB_NAME` | `ecommerce` | PostgreSQL database name |
| `DB_SSL_MODE` | `disable` | PostgreSQL SSL mode |
| `JWT_SECRET` | development key | Secret used to sign JWT access and refresh tokens |
| `JWT_EXPIRES_IN` | `24h` | Access-token lifetime |
| `REFRESH_TOKEN_EXPIRES_IN` | `720h` | Refresh-token lifetime |
| `AWS_REGION` | `us-east-1` | AWS region |
| `AWS_SECRET_KEY_ID` | `test` | AWS access key ID |
| `AWS_SECRET_ACCESS_KEY` | `test` | AWS secret access key |
| `AWS_S3_BUCKET` | `ecommerce-uploads` | S3 bucket name |
| `AWS_S3_ENDPOINT` | `http://localhost:4566` | AWS or LocalStack endpoint |
| `AWS_EVENT_QUEUE_NAME` | `ecommerce-events` | SQS event queue |
| `UPLOAD_PROVIDER` | `local` | Upload provider: `local` or `s3` |
| `UPLOAD_PATH` | `./uploads` | Local upload directory |
| `MAX_UPLOAD_SIZE` | `10485760` | Maximum upload size in bytes |
| `SMTP_HOST` | `localhost` | SMTP server host |
| `SMTP_PORT` | `1025` | SMTP server port |
| `SMTP_USERNAME` | empty | SMTP username |
| `SMTP_PASSWORD` | empty | SMTP password |
| `SMTP_FROM` | `noreply@shop.com` | Sender email address |

> [!WARNING]
> Replace the default JWT secret and database credentials before deploying publicly.

## 🌐 API URLs

| Interface | URL |
|---|---|
| Health check | `http://localhost:8080/health` |
| REST API | `http://localhost:8080/api/v1` |
| Swagger UI | `http://localhost:8080/docs/index.html` |
| RapiDoc | `http://localhost:8080/api-docs` |
| GraphQL protected endpoint | `http://localhost:8080/graphql/` |
| GraphQL public endpoint | `http://localhost:8080/graphql/public/` |
| GraphQL playground | `http://localhost:8080/playground` |
| Public GraphQL playground | `http://localhost:8080/playground/public` |
| Protected GraphQL playground | `http://localhost:8080/playground/protected` |
| Local uploads | `http://localhost:8080/uploads/...` |
| Mailpit UI | `http://localhost:8025` |

## 🔌 REST API Overview

### Authentication

| Method | Endpoint | Access |
|---|---|---|
| `POST` | `/api/v1/auth/register` | Public |
| `POST` | `/api/v1/auth/login` | Public |
| `POST` | `/api/v1/auth/refresh` | Public |
| `POST` | `/api/v1/auth/logout` | Public |

### Users

| Method | Endpoint | Access |
|---|---|---|
| `GET` | `/api/v1/users/profile` | Authenticated |
| `PUT` | `/api/v1/users/profile` | Authenticated |

### Categories

| Method | Endpoint | Access |
|---|---|---|
| `GET` | `/api/v1/categories` | Public |
| `POST` | `/api/v1/categories` | Admin |
| `PUT` | `/api/v1/categories/:id` | Admin |
| `DELETE` | `/api/v1/categories/:id` | Admin |

### Products

| Method | Endpoint | Access |
|---|---|---|
| `GET` | `/api/v1/products` | Public |
| `GET` | `/api/v1/products/:id` | Public |
| `POST` | `/api/v1/products` | Admin |
| `PUT` | `/api/v1/products/:id` | Admin |
| `DELETE` | `/api/v1/products/:id` | Admin |
| `POST` | `/api/v1/products/:id/images` | Admin |

### Cart

| Method | Endpoint | Access |
|---|---|---|
| `GET` | `/api/v1/cart` | Authenticated |
| `POST` | `/api/v1/cart/items` | Authenticated |
| `PUT` | `/api/v1/cart/items/:id` | Authenticated |
| `DELETE` | `/api/v1/cart/items/:id` | Authenticated |

### Orders

| Method | Endpoint | Access |
|---|---|---|
| `POST` | `/api/v1/orders` | Authenticated |
| `GET` | `/api/v1/orders` | Authenticated |
| `GET` | `/api/v1/orders/:id` | Authenticated |

## 🕸️ GraphQL API

The GraphQL schema includes queries and mutations for users, categories, products, carts, and orders.

Open the playground:

```text
http://localhost:8080/playground
```

Example request:

```graphql
query {
  products(page: 1, limit: 10) {
    edges {
      node {
        id
        name
        price
        stock
        category {
          name
        }
      }
    }
    pageInfo {
      page
      limit
      total
      total_pages
    }
  }
}
```

For protected GraphQL operations, send the access token as a bearer token:

```http
Authorization: Bearer <access-token>
```

Protected GraphQL endpoint:

```text
POST /graphql/
```

Public GraphQL endpoint:

```text
POST /graphql/public/
```

## 🔑 Authentication Flow

1. Register or log in.
2. Receive an access token and refresh token.
3. Send the access token with protected requests:

```http
Authorization: Bearer <access-token>
```

4. When the access token expires, use the refresh token to obtain a new pair.

Protected REST and GraphQL routes validate the JWT and place the user ID, email, and role into the request context.

## 📬 Events and Notifications

The API publishes events through Amazon SQS:

- `USER_REGISTERED`
- `USER_LOGGED_IN`

The notifier process subscribes to the `ecommerce-events` queue and sends email messages through SMTP.

When running with Docker Compose:

- LocalStack provides SQS and S3.
- Mailpit captures outgoing emails.
- Open `http://localhost:8025` to view sent email notifications.

## 🛠️ Make Commands

| Command | Description |
|---|---|
| `make build` | Build all binaries into `bin/` |
| `make run` | Run the API server |
| `make dev` | Run the API in development mode |
| `make lint` | Run golangci-lint |
| `make format` | Format Go files and organize imports |
| `make migrate-up` | Apply database migrations |
| `make migrate-down` | Roll back migrations |
| `make graph-generate` | Regenerate gqlgen GraphQL code |
| `make docs-generate` | Regenerate Swagger documentation |
| `make docker-up` | Start the Docker Compose stack |
| `make docker-down` | Stop the Docker Compose stack |

## 🧪 Development Checks

Format the code:

```bash
make format
```

Run lint checks:

```bash
make lint
```

Build every binary:

```bash
make build
```

Build and run the API directly:

```bash
go run ./cmd/api
```

## 🤝 Contributing

Contributions are welcome.

1. Fork the repository.
2. Create a feature branch.
3. Make your changes.
4. Format and test your code.
5. Submit a pull request.

Please keep the REST, GraphQL, documentation, and Docker behavior consistent whenever a feature changes.
