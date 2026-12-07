# applog 本地开发/构建
APP     := applog
BIN     := bin/$(APP)
DSN_DEV ?= postgres://applog@127.0.0.1:55432/applog_dev2?sslmode=disable

.PHONY: all build test test-integration web docker run migrate fmt vet clean

all: build

build:
	go build -trimpath -o $(BIN) ./cmd/applog

fmt:
	gofmt -w cmd internal

vet:
	go vet ./...

# 单元测试（无数据库也能跑；集成测试自动跳过）
test:
	go vet ./...
	go test ./...

# 需要先创建测试库：createdb ... applog_test
test-integration:
	APPLOG_TEST_DSN='$(DSN_DEV)' go test ./internal/store/ -run Integration -v

web:
	cd web && pnpm install --frozen-lockfile && pnpm build

docker:
	docker compose -f deploy/docker-compose.yml build

run: build
	APPLOG_DSN='$(DSN_DEV)' APPLOG_INGEST_TOKEN=dev-token APPLOG_JWT_SECRET=dev-secret \
		$(BIN) -listen :8080 -web-dir web/dist

migrate: build
	APPLOG_DSN='$(DSN_DEV)' $(BIN) -migrate-only

clean:
	rm -rf bin
