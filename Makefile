.PHONY: build up down logs ps api-health clean

build:
	docker compose build

up:
	docker compose up --build

down:
	docker compose down

logs:
	docker compose logs -f

ps:
	docker compose ps

api-health:
	curl -fsS http://localhost:$${API_PORT:-8000}/health

clean:
	docker compose down -v --remove-orphans
