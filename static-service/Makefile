build:
	@echo "Building static-service..."
	@make install
	@make clean
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/privacy_policy_get ./functions/privacy_policy/get/main.go
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/privacy_policy_text_get ./functions/privacy_policy_text/get/main.go
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/terms_of_service_get ./functions/terms_of_service/get/main.go
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/terms_of_service_text_get ./functions/terms_of_service_text/get/main.go
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/faq_get ./functions/faq/get/main.go
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/product_packaging_get ./functions/product_packaging/get/main.go
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/product_defects_get ./functions/product_defects/get/main.go
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/sizes_get ./functions/sizes/get/main.go
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/sizes_get_old ./functions/sizes/get_old/main.go
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/notification_settings_get ./functions/settings/notification_settings/get/main.go
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/maintenance_mode_get ./functions/settings/maintenance_mode/get/main.go
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/fees_get ./functions/fees/get/main.go


install:
	@echo
	dep ensure
	@echo
	npm install

deploy:
	sls deploy -v -s production

deploy-2:
	sls deploy -v -s production-2

deploy-staging:
	sls deploy -v -s staging

clean:
	rm -rf ./bin/
