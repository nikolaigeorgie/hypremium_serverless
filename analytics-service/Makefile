build:
	@echo "Building analytics service..."
	@make install
	@make purchases
	@make deals

install:
	dep ensure
	npm install

deploy:
	sls deploy -v -s production

deploy-2:
	sls deploy -v -s production-2

deploy-staging:
	sls deploy -v -s staging

purchases:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/purchases-http ./src/lambdas/purchases/http/purchases.go
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/purchases-schedule ./src/lambdas/purchases/schedule/purchases.go
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/purchases-sns ./src/lambdas/purchases/sns/purchases.go

deals:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/deals-http ./src/lambdas/deals/http/deals.go
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/deals-sns ./src/lambdas/deals/sns/deals.go

clean:
	rm -rf ./bin/
