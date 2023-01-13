
start:
	docker-compose up -d

stop:
	docker-compose down

restart: stop start

test:
	docker-compose up -d || exit 1
	docker-compose exec app go test ./...
