.PHONY: up down test lint install \
	test-custody test-audit test-admin \
	lint-custody lint-audit lint-admin

up:
	docker compose up --build -d --wait

down:
	docker compose down

install:
	npm ci --prefix services/audit
	npm ci --prefix web/admin

test: test-custody test-audit test-admin

test-custody:
	go -C services/custody test -race -count=1 ./...

test-audit:
	npm test --prefix services/audit

test-admin:
	npm test --prefix web/admin

lint: lint-custody lint-audit lint-admin

lint-custody:
	go -C services/custody vet ./...
	@out=$$(gofmt -l services/custody); \
	if [ -n "$$out" ]; then \
		echo "gofmt needed:"; \
		echo "$$out"; \
		exit 1; \
	fi
	cd services/custody && golangci-lint run ./...

lint-audit:
	npm run lint --prefix services/audit
	npm run typecheck --prefix services/audit

lint-admin:
	npm run lint --prefix web/admin
	npm run typecheck --prefix web/admin
