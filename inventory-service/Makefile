build:
	@echo "Building inventory-service..."
	@make install
	@make clean
	@make lambdas

install:
	@echo
	dep ensure
	@echo
	npm install

deploy:
	sls deploy -v -s production
	sls invoke -f auto_migrate -s production

deploy-2:
	sls deploy -v -s production-2
	sls invoke -f auto_migrate -s production-2

deploy-staging:
	sls deploy -v -s staging
	sls invoke -f auto_migrate -s staging

clean:
	rm -rf ./bin/

lambdas:
	@make auto_migrate
	@make cache_flush
	@make cache_readthrough
	@make brands
	@make categories
	@make features
	@make impressions
	@make listings
	@make offers
	@make products
	@make releases
	@make subcategories
	@make warmer

auto_migrate:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/auto_migrate ./functions/auto_migrate/main.go

cache_flush:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/cache_flush ./functions/cache/flush/main.go

cache_readthrough:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/cache_readthrough ./functions/cache/readthrough/main.go

brands:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/brands_http ./functions/brands/http/main.go

categories:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/categories_http ./functions/categories/http/main.go

features:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/features_http ./functions/features/http/main.go

impressions:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/impressions_http ./functions/impressions/http/main.go

listings:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/listings_http ./functions/listings/http/main.go
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/listings_sns ./functions/listings/sns/main.go
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/listings_schedule ./functions/listings/schedule/main.go

offers:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/offers_http ./functions/offers/http/main.go

products:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/products_http ./functions/products/http/main.go

releases:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/releases_http ./functions/releases/http/main.go

subcategories:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/subcategories_http ./functions/subcategories/http/main.go

warmer:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/warmer ./functions/warmer/main.go
