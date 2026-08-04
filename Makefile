DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable

install:
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	mv "$$(go env GOPATH)/bin/migrate" "$$(go env GOPATH)/bin/gomigrate"
	go install github.com/air-verse/air@latest

migration-up:
	gomigrate -path migrations -database "$(DATABASE_URL)" up