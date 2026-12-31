#local development: The API reads the DATABASE_URL from the environment.
DATABASE_URL=postgres://admin:admin123@localhost:5432/socialmedia?sslmode=disable&connect_timeout=5
export DATABASE_URL

.PHONY: up down run test 

#start postgres and wait until it is healthy
up:
	docker compose up -d --wait

#stop postgres (the data stays in its volume)
down:
	docker compose down

#build the API into bin/ and run it
run:
	go build -o bin/api ./cmd/api
	./bin/api

test:
	go test -v ./...
