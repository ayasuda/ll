.PHONY: generate generate-api generate-db build run

OAPI_CODEGEN_VERSION := v2.3.0
SQLC_VERSION         := v1.26.0

## generate: API コードと DB コードを両方生成する
generate: generate-api generate-db

## generate-api: openapi.yaml から Gin サーバーコードを生成する
##   出力先: internal/api/api.gen.go
generate-api:
	go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@$(OAPI_CODEGEN_VERSION) \
		--config oapi-codegen.yaml \
		../openapi.yaml

## generate-db: schema.sql + SQL クエリから Go コードを生成する
##   出力先: internal/db/（sqlc.yaml 参照）
generate-db:
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION) generate

## build: バイナリをビルドする
build:
	go build -o server .

## run: ローカルで実行する（DB 接続には環境変数が必要）
run:
	go run .
