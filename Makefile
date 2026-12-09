.PHONY: up down logs test integration

up:
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f gateway

test:
	go test ./...

integration:
	go test -tags integration -run TestTokenAgainstLocalGateway -v -timeout 6m ./...
