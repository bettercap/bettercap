TARGET   ?= bettercap
PACKAGES ?= core firewall log modules network packets session tls
PREFIX   ?= /usr/local
GO       ?= go
GOFMT    ?= gofmt

all: build

build: resources
	$(GO) build $(GOFLAGS) -o $(TARGET) .

build_with_race_detector: resources
	$(GO) build $(GOFLAGS) -race -o $(TARGET) .

resources: network/manuf.go

network/manuf.go:
	@python3 ./network/make_manuf.py

FIRMWARE_NOTICES ?= build/firmware-notices
FIRMWARE_LICENSES := $(wildcard network/usr/chips/*/firmware/LICENSE)

firmware-notices:
	@mkdir -p "$(FIRMWARE_NOTICES)"
	@for license in $(FIRMWARE_LICENSES); do \
		family=$${license#network/usr/chips/}; family=$${family%%/*}; \
		cp "$$license" "$(FIRMWARE_NOTICES)/$$family-LICENSE" || exit 1; \
	done

install: firmware-notices
	@mkdir -p "$(DESTDIR)$(PREFIX)/bin" "$(DESTDIR)$(PREFIX)/share/bettercap/firmware-notices" "$(DESTDIR)$(PREFIX)/share/bettercap/caplets"
	@cp "$(FIRMWARE_NOTICES)"/* "$(DESTDIR)$(PREFIX)/share/bettercap/firmware-notices/"
	@cp bettercap "$(DESTDIR)$(PREFIX)/bin/"

docker:
	@docker build -t bettercap:latest .

test:
	$(GO) test -covermode=atomic -coverprofile=cover.out ./...

html_coverage: test
	$(GO) tool cover -html=cover.out -o cover.out.html

benchmark: server_deps
	$(GO) test -v -run=doNotRunTests -bench=. -benchmem ./...

fmt:
	$(GOFMT) -s -w $(PACKAGES)

clean:
	$(RM) $(TARGET)
	$(RM) -r build

build-arm64: clean
	docker build -f Dockerfile.arm64 \
		--target=output \
		--output type=local,dest=. \
		.

build-armv7: clean
	docker build -f Dockerfile.armv7 \
		--target=output \
		--output type=local,dest=. \
		.

sync-arm64:
	rsync -rvzc ./bettercap ./firmware-notices pi@10.0.0.2:/home/pi/

.PHONY: firmware-notices all build build_with_race_detector resources install docker test html_coverage benchmark fmt clean
