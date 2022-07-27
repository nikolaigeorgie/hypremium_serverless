build:
	@echo "Building integration service..."
	@make install
	@make hello-world

install:
	dep ensure
	npm install

deploy:
	sls deploy -v -s production

deploy-2:
	sls deploy -v -s production-2

deploy-staging:
	sls deploy -v -s staging

hello-world:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/integration-profiles-http ./src/lambdas/integrationprofiles/http/integrationprofiles.go

clean:
	rm -rf ./bin/
