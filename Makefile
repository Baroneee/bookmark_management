.PHONY: run swagger test dev-run

run: 
	go run cmd/api/main.go

swagger:
	swag init -g cmd/api/main.go

COVERAGE_EXCLUDE = mocks|main.go|docs|test|client|config|api
COVERAGE_THRESHOLD = 80

test: 
	go test ./... -coverprofile=coverage.tmp -coverpkg=./... -covermode=atomic -p 1
	grep -vE "$(COVERAGE_EXCLUDE)" coverage.tmp > coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@total=$$(go tool cover -func=coverage.out | grep total: | awk '{print $$3}' | sed 's/%//'); if [ $$(awk -v total="$$total" -v threshold="$(COVERAGE_THRESHOLD)" 'BEGIN { print (total < threshold) ? 1 : 0 }') -eq 1 ]; then echo "Coverage ($$total%) is below threshold ($(COVERAGE_THRESHOLD)%)"; exit 1; else echo "Coverage ($$total%) meets threshold ($(COVERAGE_THRESHOLD)%)"; fi
	
dev-run: swagger run

docker-build:
	docker compose up --build -d

docker-run:
	docker compose up -d

docker-stop:
	docker compose down
	
	
