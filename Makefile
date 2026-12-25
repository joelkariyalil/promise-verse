.PHONY: build test fmt lint lint-fix build-go build-artifacts deploy update

build-go:
	@echo "Building service"
	mkdir -p bin/
	GOFLAGS=-buildvcs=true GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o bin/bootstrap ./cmd/

build-artifacts: build-go
	@echo "Packing artifacts"
	cd bin/ && zip -j -FS artifact.zip bootstrap

test:
	@echo "Testing"
	go test -timeout 30s ./...

fmt:
	@echo "Tidying"
	go mod tidy
	@echo "Formatting"
	go fmt ./...
	go tool yamlfmt -conf .ci/.yamlfmt.yml .

lint:
	go tool golangci-lint run --config .ci/.golangci.yml

lint-fix:
	go tool golangci-lint run --fix --config .ci/.golangci.yml

deploy:
	sam deploy \
		--stack-name promise-verse \
		--region us-west-2 \
		--capabilities CAPABILITY_IAM \
		--no-confirm-changeset \
		--resolve-s3 \
		--parameter-overrides \
			GoogleClientId="$(GOOGLE_CLIENT_ID)" \
			DomainPrefix="$(DOMAIN_PREFIX)" \
			GoogleClientSecret="${GOOGLE_CLIENT_SECRET}"

update:
	@echo "Updating"
	go get -u ./...
	$(MAKE) format
