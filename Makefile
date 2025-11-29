COMPOSE = docker compose
PROJECT_NAME = ticket-booking-app

POSTGRES_USER = postgres
POSTGRES_DB = ticketdb


up:
	$(COMPOSE) up --build

down:
	$(COMPOSE) down -v

rebuild:
	$(COMPOSE) down --volumes --remove-orphans
	$(COMPOSE) build --no-cache
	$(COMPOSE) up -d

restart:
	$(COMPOSE) restart app

shell:
	$(COMPOSE) exec app bash

psql:
	$(COMPOSE) exec postgresql sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'

migrate:
	$(COMPOSE) run --rm migrations

clean:
	$(COMPOSE) down --rmi all --volumes --remove-orphans