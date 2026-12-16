runpostgres:
	docker run --name postgres18.6 -p 5432:5432 -e POSTGRES_USER=root -e POSTGRES_PASSWORD=secret -d postgres:18.6-alpine

startpostgres:
	docker start postgres18.6

stoppostgres:
	docker stop postgres18.6

createdb:
	docker exec -it postgres18.6 createdb --username=root --owner=root simple_bank

dropdb:
	docker exec -it postgres18.6 dropdb --username=root --owner=root simple_bank

migrateup:
	migrate -path db/migrations -database "postgresql://root:secret@localhost:5432/simple_bank?sslmode=disable" --verbose up

migratedown:
	migrate -path db/migrations -database "postgresql://root:secret@localhost:5432/simple_bank?sslmode=disable" --verbose down
sqlc:
	sqlc generate
test:
	go test -v -cover ./...

.PHONY: createdb dropdb runpostgres startpostgres stoppostgres migrateup migratedown