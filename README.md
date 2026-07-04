# Go Tutorial — Album Store

A small REST API and web UI for managing a music album catalog. Built with Go and Gin, based on the [Go web service tutorial](https://go.dev/doc/tutorial/web-service-gin).

## Features

- List, create, and delete albums via REST API
- Simple web UI served from the same server
- In-memory storage (data resets on restart)

## Project structure

```
cmd/server/          Application entrypoint
internal/album/      Album model, store, and HTTP handlers
internal/server/     Route setup and static file serving
web/                 HTML and JavaScript frontend
```

## Requirements

- Go 1.25+

## Run

```bash
go run ./cmd/server
```

Open [http://localhost:8080](http://localhost:8080) in your browser.

## API

| Method | Path           | Description      |
|--------|----------------|------------------|
| GET    | `/albums`      | List all albums  |
| POST   | `/albums`      | Create an album  |
| GET    | `/albums/:id`  | Get one album    |
| DELETE | `/albums/:id`  | Delete an album  |

### Example

```bash
curl http://localhost:8080/albums

curl -X POST http://localhost:8080/albums \
  -H "Content-Type: application/json" \
  -d '{"title":"Kind of Blue","artist":"Miles Davis","price":29.99}'

curl -X DELETE http://localhost:8080/albums/1
```

## Tech stack

- [Go](https://go.dev/)
- [Gin](https://github.com/gin-gonic/gin) — HTTP router
- Vanilla HTML / JavaScript — frontend
