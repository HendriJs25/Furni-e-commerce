VERSION ?=

.PHONY: check-version setup deploy-backend migrate-up migrate-down migrate-force migrate-version seed up build down

check-version:
	@test -n "$(VERSION)" || (echo "VERSION is required. Example: make migrate-force VERSION=1" && exit 1)

setup: build
	docker compose up -d --wait furni-db
	$(MAKE) migrate-up
	$(MAKE) seed
	docker compose up -d --wait backend
	docker compose up -d nginx

deploy-backend:
	docker compose build backend
	docker compose up -d --wait furni-db
	$(MAKE) migrate-up
	docker compose up -d backend
	$(MAKE) nginx-reload

nginx-reload:
	docker compose exec nginx nginx -t
	docker compose exec nginx nginx -s reload

nginx-restart:
	docker compose up -d --no-deps --force-recreate nginx

migrate-up:
	docker compose run --rm backend migrate up

migrate-down:
	docker compose run --rm backend migrate down

migrate-force: check-version
	docker compose run --rm backend migrate force -- $(VERSION)

migrate-version:
	docker compose run --rm backend migrate version

seed:
	docker compose run --rm backend seed

up:
	docker compose up -d

build:
	docker compose build

down:
	docker compose down