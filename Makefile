.PHONY: default start stop restart test image deploy benchmark clean

default: benchmark image

start:
	docker-compose up -d

stop:
	docker-compose down

restart: stop start

test:
	docker-compose up -d || exit 1
	docker-compose exec app go test -v -coverprofile=/tmp/coverage.out ./... || exit 1
	docker-compose exec app go tool cover -html=/tmp/coverage.out -o coverage.html

image:
	docker build -t aggregation_service:latest -f docker/Dockerfile service-simple
	docker save aggregation_service:latest | gzip > ./build/aggregation_service.tar.gz

deploy:
	test -f ./build/aggregation_service.tar.gz || exit 1
	./docker/deploy.sh

benchmark:
	go build -o ./build/benchmark ./service-simple/cmd/benchmark/benchmark.go

clean:
	rm ./build/benchmark
	rm ./build/aggregation_service.tar.gz
