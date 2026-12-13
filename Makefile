.PHONY: clean build test sidecar_image images_release unit-tests splitio/commitsha.go

# Setup defaults
GO ?=go
DOCKER ?= docker
SHELL = /usr/bin/env sh

# platforms included in the published multi-arch docker images
PLATFORM_STR ?= linux/amd64,linux/arm64

VERSION	:= $(shell cat splitio/version.go | grep 'const Version' | sed 's/const Version = //' | tr -d '"')
COMMIT_SHA := $(shell if [ -n "$${GITHUB_SHA}" ]; then printf '%.7s' "$${GITHUB_SHA}"; else git rev-parse --short=7 HEAD; fi)
COMMIT_SHA_FILE := splitio/commitsha.go

GO_FILES := $(shell find . -name "*.go" -not -name "$(COMMIT_SHA_FILE)") go.sum
ENFORCE_FIPS := -tags enforce_fips

CONFIG_TEMPLATE ?= splitd.yaml.tpl
COVERAGE_FILE ?= coverage.out


default: help

## generate go.sum from go.mod
go.sum: go.mod
	go mod tidy

## delete built assets
clean:
	rm -Rf splitcli \
		splitd \
		splitd-linux-amd64-$(VERSION).bin \
		splitd-darwin-amd64-$(VERSION).bin \
		splitd-linux-arm-$(VERSION).bin \
		splitd-darwin-arm-$(VERSION).bin \
		splitd-linux-amd64-fips-$(VERSION).bin

## build binaries for this platform
build: splitd splitcli sdhelper

## print current commit SHA (from repo metadata if local, from env-var if GHA)
printsha:
	@echo $(COMMIT_SHA)


## run all tests
test: unit-tests

## run go unit tests
unit-tests:
	$(GO) test ./... -count=1 -race -coverprofile=$(COVERAGE_FILE)

## display unit test coverage derived from last test run (use `make test display-coverage` for up-to-date results)
display-coverage: coverage.out
	go tool cover -html=coverage.out

## build splitd for local machine
splitd: $(GO_FILES) $(COMMIT_SHA_FILE)
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o splitd cmd/splitd/main.go

## build splitd for local machine
splitd-fips: $(GO_FILES) $(COMMIT_SHA_FILE)
	CGO_ENABLED=0 GOFIPS140=v1.26.0 go build -trimpath -ldflags="-s -w" -o $@ $(ENFORCE_FIPS) cmd/splitd/main.go

## build splitcli for local machine
splitcli: $(GO_FILES)
	go build -o splitcli cmd/splitcli/main.go

## regenerate config file template with defaults
$(CONFIG_TEMPLATE): $(SOURCES) sdhelper
	./sdhelper -command="gen-config-template" > $(CONFIG_TEMPLATE)
## build splitd helper (for code/doc generation purposes only)
sdhelper: $(GO_FILES)
	go build -o sdhelper cmd/sdhelper/main.go

## build & push multi-arch (amd64 + arm64) docker images for sidecar (requires buildx + qemu)
images_release: # entrypoints
	$(DOCKER) buildx build --platform=$(PLATFORM_STR) --push \
		-t splitsoftware/splitd-sidecar:latest -t splitsoftware/splitd-sidecar:$(VERSION) \
		--build-arg COMMIT_SHA=$(COMMIT_SHA) \
		-f infra/sidecar.Dockerfile .
	$(DOCKER) buildx build --platform=$(PLATFORM_STR) --push \
		-t splitsoftware/splitd-sidecar-fips:latest -t splitsoftware/splitd-sidecar-fips:$(VERSION) \
		--build-arg FIPS_MODE=enabled --build-arg COMMIT_SHA=$(COMMIT_SHA) \
		-f infra/sidecar.Dockerfile .

## build release for binaires
binaries_release: splitd-linux-amd64-$(VERSION).bin \
	splitd-darwin-amd64-$(VERSION).bin \
	splitd-linux-arm-$(VERSION).bin \
	splitd-darwin-arm-$(VERSION).bin \
	splitd-linux-amd64-fips-$(VERSION).bin

$(COVERAGE_FILE): unit-tests

$(COMMIT_SHA_FILE):
	@echo "package splitio" > $(COMMIT_SHA_FILE)
	@echo "" >> $(COMMIT_SHA_FILE)
	@echo "const CommitSHA = \"$(COMMIT_SHA)\"" >> $(COMMIT_SHA_FILE)

splitd-linux-amd64-$(VERSION).bin: $(GO_FILES)
	CGO_ENABLED=0 GOARCH=amd64 GOOS=linux $(GO) build -trimpath -ldflags="-s -w" -o $@ cmd/splitd/main.go

splitd-linux-amd64-fips-$(VERSION).bin: $(GO_FILES)
	CGO_ENABLED=0 GOFIPS140=v1.26.0 GOARCH=amd64 GOOS=linux $(GO) build -trimpath -ldflags="-s -w" -o $@ $(ENFORCE_FIPS) cmd/splitd/main.go

splitd-darwin-amd64-$(VERSION).bin: $(GO_FILES)
	CGO_ENABLED=0 GOARCH=amd64 GOOS=darwin $(GO) build -trimpath -ldflags="-s -w" -o $@ cmd/splitd/main.go

splitd-linux-arm-$(VERSION).bin: $(GO_FILES)
	CGO_ENABLED=0 GOARCH=arm64 GOOS=linux $(GO) build -trimpath -ldflags="-s -w" -o $@ cmd/splitd/main.go

splitd-darwin-arm-$(VERSION).bin: $(GO_FILES)
	CGO_ENABLED=0 GOARCH=arm64 GOOS=darwin $(GO) build -trimpath -ldflags="-s -w" -o $@ cmd/splitd/main.go

# Help target borrowed from: https://docs.cloudposse.com/reference/best-practices/make-best-practices/
## This help screen
help:
	@printf "Available targets:\n\n"
	@awk '/^[a-zA-Z\-\_0-9%:\\]+/ { \
	    helpMessage = match(lastLine, /^## (.*)/); \
		if (helpMessage) { \
		    helpCommand = $$1; \
		    helpMessage = substr(lastLine, RSTART + 3, RLENGTH); \
		    gsub("\\\\", "", helpCommand); \
		    gsub(":+$$", "", helpCommand); \
		    printf "  \x1b[32;01m%-35s\x1b[0m %s\n", helpCommand, helpMessage; \
		} \
	    } \
	    { lastLine = $$0 }' $(MAKEFILE_LIST) | sort -u
	@printf "\n"
