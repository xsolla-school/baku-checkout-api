DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable

install:
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	mv "$$(go env GOPATH)/bin/migrate" "$$(go env GOPATH)/bin/gomigrate"
	go install github.com/air-verse/air@latest

migration-up:
	gomigrate -path migrations -database "$(DATABASE_URL)" up

migration-create:
	gomigrate create -seq -ext sql -dir migrations $(NAME)

seed:
	docker exec -i xsolla-checkout-postgres psql -U postgres -d postgres -c "\
		INSERT INTO orders (user_id, total, status) \
		SELECT (i % 1000) + 1, \
		       (random() * 5000)::int, \
		       (ARRAY['pending','paid','failed','shipped'])[1 + (i % 4)] \
		FROM generate_series(1, 500000) AS i; \
		ANALYZE orders;"

analyze:
	docker exec -i xsolla-checkout-postgres psql -U postgres -d postgres -c "\
		EXPLAIN (ANALYZE, BUFFERS) \
		SELECT * \
		FROM orders \
		WHERE user_id = 100 \
		  AND status = 'paid';"
