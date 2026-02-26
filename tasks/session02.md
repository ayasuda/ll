# Session 02 — Book CRUD + 認証モック（POC）

## Goal
Book の CRUD を最低限動く形で実装し、POC用の認証モック（ヘッダ存在チェック）を導入する。

---

## Deliverables（成果物）

### 1) API（OpenAPI更新）
`openapi.yaml` に以下を追加/確定する（詳細設計は最小でOK）：

#### Employee（社員向け）
- `GET /employee/books`（検索・一覧）
- `GET /employee/books/{id}`（詳細）
※ どちらも `X-EMPLOYEE-TOKEN` 必須（存在チェックのみ）

#### Admin（管理者向け）
- `POST /admin/books`（作成）
- `PATCH /admin/books/{id}`（更新）
- `DELETE /admin/books/{id}`（削除）
- `GET /admin/books`（一覧：任意。実装負担が大きければ省略可）
※ Admin 側の認証は今回は未導入（POC）。未決定事項として docs に明記。

---

### 2) DB（schema.sql 更新 or migrations導入済み前提）
Book CRUD に必要な最小の列が揃っていること：

- `books.id`（PK）
- `books.title`
- `books.author`
- `books.stock`（在庫数）
- `books.created_at`
- `books.updated_at`

※ ここで追加した列がある場合は、適用方法も README に追記。

---

### 3) Backend 実装（Go + Gin）
- `GET /employee/books`
- `GET /employee/books/{id}`
- `POST /admin/books`
- `PATCH /admin/books/{id}`
- `DELETE /admin/books/{id}`
- `/healthz` は引き続き利用可能

#### 認証モック（必須）
- Gin middleware を追加し、employee 系ルートに適用する
- `X-EMPLOYEE-TOKEN` ヘッダが **存在しない** 場合は `401` を返す
- ヘッダがあれば通す（トークンの中身検証・DB照合は禁止）

---

### 4) 生成ツール導線（維持）
- oapi-codegen / sqlc を使う前提を崩さない
- 必要な生成手順が README に明記されている
- 生成結果の差分がコミットされている（生成物をコミットする方針なら）

---

### 5) 動作確認（最低限）
- `docker compose up --build` が通る
- employee books API はヘッダ無しで 401、ヘッダ有りで 200 を返す
- admin CRUD が 200/201 相当で動く（簡易でOK）
- DB に対して CRUD が反映される

---

## Non-Goals（このセッションではやらない）
- 認証/認可の本実装（管理者ログイン、トークン検証、ロール管理など）
- バリデーションの作り込み（最小限でOK）
- ページUIの作り込み（フロント実装は不要）
- 予約/貸出/履歴の実装

---

## ルール / 制約（重要）
- 仕様を推測で増やさない
- 過剰設計禁止（将来のための拡張ポイント作り込み禁止）
- 既存ファイルの大改造禁止
- 不明点は docs/ARCHITECTURE.md に「未決定事項」として追記

---

## 未決定事項（docs に残す）
- Admin 側の認証方式（今回未導入）
- 検索条件（タイトル/著者/部分一致/ページング等）の詳細
- stock の厳密ルール（貸出・予約との整合は session02 対象外）

---

## Done Definition（完了条件）
- tasks/session02.md の Deliverables が満たされている
- `X-EMPLOYEE-TOKEN` middleware が employee ルートに適用され、ヘッダ無しで 401 になる
- Book CRUD が DB と接続して動く（最低限）
- `docker compose up --build` で起動し続ける
- docs に未決定事項が追記されている（推測で埋めていない）
