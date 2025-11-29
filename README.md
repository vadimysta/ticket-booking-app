# Ticket Booking App

#### A REST API service for managing events and tickets.

#### Supports user registration, authentication via JWT, and CRUD operations for events and tickets.

## Tech Stack

- **Go (Golang)**
- **Fiber** — fast HTTP framework
- **PostgreSQL**
- **GORM** — ORM for Go
- **Docker & Docker Compose**
- **JWT (golang-jwt/jwt/v5)**
- **bcrypt** — password hashing
- **slog** — structured logging
  
## CMD
```
main.go # Entry point for the compiler
```

## Config
```
config.yaml # Secret parameters for the project
```

## Struct internal 
```
internal/
│
├── app/                 # App initializer: routes, middleware, Fiber setup
│
├── config/              # Configuration loading (env, DB settings, etc.)
│
├── http-server/
│   └── handlers/        # HTTP handlers (controllers) for auth, users, events, tickets
│
├── lib/                 # Utils: JWT, password hashing, helpers
│
├── logger/              # slog logger initialization
│
├── middleware/          # JWT middleware, logging middleware
│
├── model/               # GORM models (User, Event, Ticket)
│
├── repository/          # Database layer (CRUD for models)
│
└── storage/             # DB connection and migrations
```

## Clone 

```bash
git clone https://github.com/vadimysta/ticket-booking-app
cd ticket-booking-app
```

## Start docker containers

```bash
make up
```

## Environment Variables

```
.env
```

## Migrations

#### Database & Migrations
##### The project supports PostgreSQL and database migrations via tools like golang-migrate or migrate.

```
./migrations
```

## Makefile

##### Makefile is used to shorten the commands to run the project

```
./Makefile
```

## Docker and docker-compose

```
Dockerfile # for building the image and dependencies of our project

docker-compose # docker-compose to run multiple or more container images
```

## Conclusion

##### There are no more plans for the project at the moment. But if you are interested, you can commit something 🤗