.PHONY: all hello

all: hello

hello:
	@printf "Hello lovely human\n"

#---------------
#-- Dependencies
#---------------
.PHONY: deps
deps:
	@printf "Downloading deps...\n"
	@go mod tidy && go mod download
	@printf "Downloaded deps...\n"

#---------------
#-- Tests
#---------------
tests:
	@printf "Running tests...\n"
	@go test ./... -count=1 -race
	@printf "Run tests.\n"

#---------------
#-- Code linting
#---------------
.PHONY: lint
lint: download-lint
	@echo "Linting code...\n"
	@golangci-lint run --fix ./...
	@echo "Linted code.\n"

check-lint: download-lint
	@echo "Checking lint code...\n"
	@golangci-lint run
	@echo "Checked lint code.\n"

download-lint:
	@printf "Downloading golangci-lint...\n"
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.11.4
	@printf "Downloaded golangci-lint.\n"

#---------------
#-- Code generation
#---------------
.PHONY: generate
generate: download-mockgen download-gowrap
	@printf "Generating code...\n"
	@go generate ./...
	@printf "Generated code.\n"

download-gowrap:
	@printf "Downloading gowrap...\n"
	@go install github.com/hexdigest/gowrap/cmd/gowrap@v1.3.1
	@printf "Downloaded gowrap.\n"

download-mockgen:
	@printf "Downloading mockgen...\n"
	@go install go.uber.org/mock/mockgen@v0.6.0
	@printf "Downloaded mockgen.\n"

check-generate:
	@printf "Checking for uncommitted changes...\n"
	@CHANGES=$$(git status -s --porcelain); \
	if [ ! -z "$${CHANGES}" ]; \
	then \
		echo "Please check your changes after running make generate:"; \
		git status; \
		exit 1; \
	fi
	@printf "Checked uncommitted changes.\n"
