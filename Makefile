build:
	@echo
	@cd ./analytics-service && make build
	@echo
	# @cd ./integration-service && make build
	# @echo
	@cd ./inventory-service && make build
	@echo
	@cd ./shipping-service && make build
	@echo
	@cd ./static-service && make build
	@echo
	@cd ./user-service && make build

deploy:
	@echo
	@cd ./analytics-service && make deploy
	@echo
	# @cd ./integration-service && make deploy
	# @echo
	@cd ./inventory-service && make deploy
	@echo
	@cd ./shipping-service && make deploy
	@echo
	@cd ./static-service && make deploy
	@echo
	@cd ./user-service && make deploy

deploy-2:
	@echo
	@cd ./analytics-service && make deploy-2
	@echo
	# @cd ./integration-service && make deploy-2
	# @echo
	@cd ./inventory-service && make deploy-2
	@echo
	@cd ./shipping-service && make deploy-2
	@echo
	@cd ./static-service && make deploy-2
	@echo
	@cd ./user-service && make deploy-2

deploy-staging:
	@echo
	@cd ./analytics-service && make deploy-staging
	@echo
	# @cd ./integration-service && make deploy-staging
	# @echo
	@cd ./inventory-service && make deploy-staging
	@echo
	@cd ./shipping-service && make deploy-staging
	@echo
	@cd ./static-service && make deploy-staging
	@echo
	@cd ./user-service && make deploy-staging
