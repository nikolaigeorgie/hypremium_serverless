build:
	@echo "Building shipping-service..."
	@make install
	@make clean
	@make auto_migrate
	@make lambdas

install:
	@echo
	dep ensure
	@echo
	npm install

clean:
	rm -rf ./bin/

deploy:
	sls deploy -v -s production
	sls invoke -f auto_migrate -s production

deploy-2:
	sls deploy -v -s production-2
	sls invoke -f auto_migrate -s production-2

deploy-staging:
	sls deploy -v -s staging
	sls invoke -f auto_migrate -s staging

lambdas:
	@make addresses
	@make orders
	@make inbound_shipments
	@make outbound_shipments
	@make warmer

addresses:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/addresses_http ./functions/addresses/http/main.go

auto_migrate:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/auto_migrate ./functions/auto_migrate/main.go

inbound_shipments:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/inbound_shipments_http ./functions/inbound_shipments/http/main.go

orders:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/orders_http ./functions/orders/http/main.go
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/orders_sns ./functions/orders/sns/main.go

outbound_shipments:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/outbound_shipments_http ./functions/outbound_shipments/http/main.go

warmer:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/warmer ./functions/warmer/main.go
