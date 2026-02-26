# 社内図書貸出アプリ

## 概要

会社内の図書を社員が借りるためのアプリケーション。

- 管理者向け Web アプリ
- 社員向け Web アプリ
- 共通バックエンド
- 期限超過リマインド用バッチ

---

## システム構成

| コンポーネント      | 技術スタック                                      | ポート  |
|---------------------|--------------------------------------------------|---------|
| frontend-admin      | Vue 3 + Vite                                     | 3001    |
| frontend-employee   | Vue 3 + Vite                                     | 3002    |
| backend             | Go + Gin + oapi-codegen + sqlc + PostgreSQL      | 8080    |
| batch               | Python + psycopg2                                | —       |
| postgres            | PostgreSQL 15                                    | 5432    |

---

## 起動手順

### 前提

- Docker および Docker Compose が利用可能なこと

### 手順

```bash
# 1. 環境変数ファイルを準備する
cp .env.example .env
# 必要に応じて .env のパスワード等を編集する

# 2. 全サービスをビルドして起動する
docker compose up --build

# 3. 動作確認
#    backend ヘルスチェック
curl http://localhost:8080/healthz
#    管理者画面
open http://localhost:3001
#    社員向け画面
open http://localhost:3002
```

> **Note**: `batch` サービスは起動後に1回処理を実行してアイドル状態になります。
> 本番環境では cron / Kubernetes CronJob 等のスケジューラーに置き換えてください。

---

## ディレクトリ構成

```
.
├── CLAUDE.md
├── ARCHITECTURE.md
├── README.md
├── docker-compose.yaml
├── .env.example
├── schema.sql              # DBスキーマ定義
├── openapi.yaml            # API仕様（骨組み）
├── backend/                # Go + Gin
│   ├── go.mod
│   ├── main.go
│   ├── Dockerfile
│   ├── Makefile
│   ├── oapi-codegen.yaml
│   ├── sqlc.yaml
│   └── internal/
│       └── db/
│           └── queries/    # sqlc クエリ定義
├── batch/                  # Python
│   ├── main.py
│   ├── requirements.txt
│   └── Dockerfile
├── frontend-admin/         # Vue 3 + Vite（管理者向け）
│   ├── package.json
│   ├── vite.config.js
│   ├── index.html
│   ├── src/
│   └── Dockerfile
├── frontend-employee/      # Vue 3 + Vite（社員向け）
│   ├── package.json
│   ├── vite.config.js
│   ├── index.html
│   ├── src/
│   └── Dockerfile
└── tasks/
```

---

## コード生成（backend）

backend では OpenAPI スペックと SQL クエリから Go コードを自動生成します。

```bash
cd backend

# oapi-codegen: openapi.yaml → internal/api/api.gen.go
make generate-api

# sqlc: schema.sql + internal/db/queries/*.sql → internal/db/*.go
make generate-db

# 両方まとめて実行
make generate
```

詳細は `backend/Makefile` を参照。

---

## 開発フロー（Claude Code前提）

1. `tasks/sessionN.md` を作成
2. `main` からブランチ作成
3. Claude にタスクを実行させる
4. PR単位でレビュー

---

## 管理者画面（frontend-admin）

### アクセス方法

`docker compose up --build` 起動後、ブラウザで以下を開く:

```
http://localhost:3001
```

- **Books 管理タブ**: 図書の一覧表示・新規作成・編集・削除
- **予約承認タブ**: pending 状態の予約を一覧表示し、承認/却下を実行

### 環境変数

| 変数名              | デフォルト値              | 説明                                   |
|---------------------|--------------------------|----------------------------------------|
| `VITE_API_BASE_URL` | `http://localhost:8080`  | バックエンド API のベース URL           |

`docker compose` 起動時は `${VITE_API_BASE_URL:-http://localhost:8080}` が使われます。
ローカル開発（`npm run dev`）では `.env` ファイルに `VITE_API_BASE_URL=http://localhost:8080` を設定してください。

### ローカル開発（コンテナ不使用）

```bash
cd frontend-admin
cp .env.example .env   # VITE_API_BASE_URL を設定
npm install
npm run dev            # http://localhost:5173 でアクセス可能
```

> **Note**: 管理者認証は未実装（POC）。ログイン画面なしで直接アクセスできます。

---

## 社員画面（frontend-employee）

### アクセス方法

`docker compose up --build` 起動後、ブラウザで以下を開く:

```
http://localhost:3002
```

- **書籍検索 / 予約タブ**: 書籍の一覧表示・タイトル/著者でのフロント側フィルタ・予約ボタン
- **貸出履歴タブ**: 自分の貸出履歴（book_id / due_date / returned_at）

### 認証方式

**方式A（最小・固定トークン）** を採用。
環境変数 `VITE_EMPLOYEE_TOKEN` で指定したトークンをすべてのリクエストの `X-EMPLOYEE-TOKEN` ヘッダに付与する。
ログイン画面・トークン検証は実装していない（POC）。

### 環境変数

| 変数名                 | デフォルト値              | 説明                                      |
|------------------------|--------------------------|-------------------------------------------|
| `VITE_API_BASE_URL`    | `http://localhost:8080`  | バックエンド API のベース URL              |
| `VITE_EMPLOYEE_TOKEN`  | `devtoken`               | X-EMPLOYEE-TOKEN ヘッダに付与するトークン |

`docker compose` 起動時は `.env` の値が使われます（未設定時はデフォルト値）。

### ローカル開発（コンテナ不使用）

```bash
cd frontend-employee
# .env ファイルを作成して環境変数を設定
echo "VITE_API_BASE_URL=http://localhost:8080" > .env
echo "VITE_EMPLOYEE_TOKEN=devtoken" >> .env
npm install
npm run dev   # http://localhost:5173 でアクセス可能
```

> **Note**: 社員認証は POC のため固定トークン方式。ログイン画面はありません。

---

## CORS 設定（開発環境向け暫定対応）

backend は以下の CORS 設定を適用しています（`backend/main.go`）。

| 項目              | 設定値                                          |
|-------------------|-------------------------------------------------|
| Allowed Origins   | `http://localhost:3001`, `http://localhost:3002` |
| Allowed Methods   | `GET, POST, PATCH, DELETE, OPTIONS`              |
| Allowed Headers   | `Content-Type`, `X-EMPLOYEE-TOKEN`               |
| Credentials       | false（Cookie 不使用）                           |

> **Note**: これは開発環境（POC）向けの暫定設定です。本番運用時はオリジンを環境変数で管理し、必要なオリジンのみを許可してください。
>
> オリジンを追加する場合は `backend/main.go` の `AllowOrigins` スライスに追記してください。

---

## 現在のステータス

- [x] session01: 設計骨格の整備（docker-compose / openapi / schema / healthcheck）
- [x] session02: Book CRUD + 認証モック（X-EMPLOYEE-TOKEN 存在チェック）
- [x] session03: 予約・貸出の最小実装（reservations/loans CRUD + admin approve/reject）
- [x] session04: 管理者向けフロント最小実装（Books 管理 + 予約承認 UI）
- [x] session05: 社員向けフロント最小実装（書籍検索 / 予約 / 貸出履歴 UI）
- [ ] 認証・認可の本実装（方式未決定）
- [ ] 予約・貸出ビジネスロジック実装
