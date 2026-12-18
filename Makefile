

GO           ?= go
GOFMT        ?= $(GO)fmt

BIN_DIR ?= $(shell pwd)/build
override VERSION = $(shell cat VERSION)
REVERSION ?=$(shell git log -1 --pretty="%H")
BRANCH ?=$(shell git rev-parse --abbrev-ref HEAD)
TIME ?= $(shell date -u '+%Y-%m-%dT%H:%M:%SZ')
DOCKER ?= docker
IMAGE ?= redfish-exporter:local


all: fmt style build docker-build docker-apk

style:
	@echo ">> checking code style"
	! $(GOFMT) -d $$(find . -path ./vendor -prune -o -name '*.go' -print) | grep '^'

check_license:
	@echo ">> checking license header"
	@licRes=$$(for file in $$(find . -type f -iname '*.go' ! -path './vendor/*') ; do \
               awk 'NR<=3' $$file | grep -Eq "(Copyright|generated|GENERATED)" || echo $$file; \
       done); \
       if [ -n "$${licRes}" ]; then \
               echo "license header checking failed:"; echo "$${licRes}"; \
               exit 1; \
       fi

build:
	@echo ">> building binaries"
	$(GO) build -o build/redfish_exporter -ldflags  '-X "main.Version=$(VERSION)" -X  "main.BuildRevision=$(REVERSION)" -X  "main.BuildBranch=$(BRANCH)" -X "main.BuildTime=$(TIME)"'

docker-build:
	$(DOCKER) buildx build --pull --load --target runtime -t "$(IMAGE)" \
		--build-arg REVERSION="$(REVERSION)" --build-arg BRANCH="$(BRANCH)" --build-arg TIME="$(TIME)" .

docker-apk:
	$(DOCKER) buildx build --pull --target apk-artifacts --output type=local,dest=build/apk \
		--build-arg REVERSION="$(REVERSION)" --build-arg BRANCH="$(BRANCH)" --build-arg TIME="$(TIME)" .

lint:
	$(DOCKER) buildx build --pull --target lint .

fmt:
	@echo ">> format code style"
	$(GOFMT) -w $$(find . -path ./vendor -prune -o -name '*.go' -print)

clean:
	rm -rf $(BIN_DIR)

.PHONY: all style check_license build docker-build docker-apk lint fmt clean