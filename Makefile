DC=docker-compose
D_ENV := --env-file ./cmd/.env

.PHONY: run stop clean

stop:
	@echo "Stopping containers.."
	$(DC) down || exit 0

run: stop clear
	@echo "Deploying db and go app in containers.."
	$(DC) up --build

clear:
	cls

clean:
	@echo "Stopping and cleaning the containers.."
	$(DC) down --volumes || exit 0
