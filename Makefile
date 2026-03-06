run:
	go run ./cmd

swagger:
	swag init -g cmd/main.go

migrate:
	goose -dir migrations postgres $$DB_URL up