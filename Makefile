.PHONY: build
build:
	docker compose build

.PHONY: up
up:
	docker compose up job-scheduler

down:
	docker compose down -v
