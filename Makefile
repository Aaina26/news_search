postgres:
	docker run --name some-postgres -p 5432:5432 -e POSTGRES_USER=root -e POSTGRES_PASSWORD=secret -d postgres:17-alpine
createdb:
	docker exec -it some-postgres createdb --username=root --owner=root news_db
dropdb:
	docker exec -it some-postgres dropdb news_db
migrateup:
	migrate --path db/migrations --database "postgresql://root:secret@localhost:5432/news_db?sslmode=disable" --verbose up
migratedown:
	migrate --path db/migrations --database "postgresql://root:secret@localhost:5432/news_db?sslmode=disable" --verbose down
sqlc:
	sqlc generate
.PHONY: postgres createdb dropdb migrateup migratedown sqlc