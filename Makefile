.PHONY: run swagger test dev-run docker-push
IMG_NAME=baroneee/baronee
GIT_TAG := $(shell git describe --tags --exact-match --abbrev=0 2>/dev/null)
IMG_TAG := latest

ifneq ($(GIT_TAG),)
	IMG_TAG := $(GIT_TAG)
endif

run: 
	go run cmd/api/main.go

swagger:
	swag init -g cmd/api/main.go

COVERAGE_EXCLUDE = mocks|main.go|docs|test|client|config|api
COVERAGE_THRESHOLD = 40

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

COVERAGE_FOLDER = ./test-output

docker-test: 
	mkdir -p $(COVERAGE_FOLDER)
	docker buildx build --build-arg COVERAGE_EXCLUDE="$(COVERAGE_EXCLUDE)" --progress=plain --target test -t test:test --output=$(COVERAGE_FOLDER) .
	@total=$$(go tool cover -func=coverage.out | grep total: | awk '{print $$3}' | sed 's/%//'); if [ $$(awk -v total="$$total" -v threshold="$(COVERAGE_THRESHOLD)" 'BEGIN { print (total < threshold) ? 1 : 0 }') -eq 1 ]; then echo "Coverage ($$total%) is below threshold ($(COVERAGE_THRESHOLD)%)"; exit 1; else echo "Coverage ($$total%) meets threshold ($(COVERAGE_THRESHOLD)%)"; fi
	
DOCKER_USERNAME ?=
DOCKER_PASSWORD ?=

docker-login:
	echo "$(DOCKER_PASSWORD)" | docker login -u "$(DOCKER_USERNAME)" --password-stdin

docker-release:
	docker push $(IMG_NAME):$(IMG_TAG)

docker-push:
	docker tag bookmark_service:dev $(IMG_NAME):$(IMG_TAG)
	docker push $(IMG_NAME):$(IMG_TAG)