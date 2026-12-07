# Local development. The API reads DATABASE_URL from the environment.
DATABASE_URL ?= postgres://socialnetwork:socialnetwork@localhost:5432/socialnetwork?sslmode=disable&connect_timeout=5
export DATABASE_URL

.PHONY: up down run vd test seed

# start Postgres and wait until it is healthy
up:
	docker compose up -d --wait

# stop Postgres (the data stays in its volume)
down:
	docker compose down

# build the API into bin/ and run it
run:
	go build -o bin/api ./cmd/api
	./bin/api

# removes the container, related network and volume
vd:
	docker compose down -v

test:
	go test -race ./...

# fill the database with a graph of 100,000 users (it empties it first)
seed:
	go run ./cmd/seed --users 100000 --seed 1
