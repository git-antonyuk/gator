start-db:
	brew services start postgresql@15

start-db-client: 
	psql postgres

generate-sqlc-orm:
	sqlc generate

migration-up: 
	cd ./sql/schema && goose postgres "postgres://alex:@localhost:5432/gator" up

migration-down: 
	cd ./sql/schema && goose postgres "postgres://alex:@localhost:5432/gator" down