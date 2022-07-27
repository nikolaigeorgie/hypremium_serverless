build:
	@echo "Building user-service..."
	@make install
	@make clean
	@make auto_migrate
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
	@make analytics_token
	@make recaptcha
	@make notification_logs
	@make mail_subscribers
	@make transaction_logs
	@make seller_profiles
	@make user_settings
	@make users
	@make warmer

auto_migrate:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/auto_migrate ./functions/auto_migrate/main.go

analytics_token:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/analytics_token_http ./functions/analytics_token/http/main.go

recaptcha:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/recaptcha_http ./functions/recaptcha/http/main.go

notification_logs:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/notification_logs_http ./functions/notification_logs/http/main.go

mail_subscribers:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/mail_subscribers_http ./functions/mail_subscribers/http/main.go

seller_profiles:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/seller_profiles_http ./functions/seller_profiles/http/main.go
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/seller_profiles_sns ./functions/seller_profiles/sns/main.go

transaction_logs:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/transaction_logs_http ./functions/transaction_logs/http/main.go
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/transaction_logs_sns ./functions/transaction_logs/sns/main.go
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/transaction_logs_schedule ./functions/transaction_logs/schedule/main.go

user_settings:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/user_settings_http ./functions/user_settings/http/main.go

users:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/users_http ./functions/users/http/main.go
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/users_cognito ./functions/users/cognito/main.go
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/users_sns ./functions/users/sns/main.go

warmer:
	env GOOS=linux go build -ldflags="-s -w" -o ./bin/warmer ./functions/warmer/main.go
