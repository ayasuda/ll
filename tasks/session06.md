ession 06 — バグ修正（CORS：admin frontend → backend）

## Goal
`frontend-admin (http://localhost:3001)` から `backend (http://localhost:8080)` への API 呼び出しが
CORS によりブロックされている問題を解消し、管理画面から `/admin/books` 等の API が正常に呼べるようにする。

現状エラー：
> Access to fetch at 'http://localhost:8080/admin/books' from origin 'http://localhost:3001' has been blocked by CORS policy  
> Response to preflight request doesn't pass access control check: No 'Access-Control-Allow-Origin' header...

---

## 症状 / 原因（想定）
- ブラウザが **preflight (OPTIONS)** を送るが、backend が適切な CORS ヘッダを返していない
- または OPTIONS を 404/405 で落としている
- admin/employee のフロントが別 origin（3001/3002等）なので、backend 側で許可が必要

---

## Deliverables（成果物）
- backend に CORS 設定を追加し、以下が満たされる：
  - `Origin: http://localhost:3001` からの preflight が成功する
  - `GET/POST/PATCH/DELETE` が成功する
  - `docker compose up --build` で動作確認できる
- CORS 設定の方針を docs か README に短く記録する（開発環境向けの暫定である旨）

---

## 作業内容（必ずこの順で）
1. backend のルーティングで OPTIONS が落ちているか確認（ログ/実機）
2. Gin の CORS middleware を導入（開発環境のみでOK）
3. 許可 origin を **明示的に** 設定する（`*` は原則使わない。必要なら理由を明記）
4. `OPTIONS /admin/books`（および必要なら `/employee/*`）が 204/200 で返ることを確認
5. admin front からの API 呼び出しが成功することを確認

---

## 実装方針（POC / 開発環境向け）
- backend に CORS middleware を追加する（Gin の標準/準標準手段を使用）
- Allowed Origins：
  - `http://localhost:3001`（admin）
  - `http://localhost:3002`（employee が存在する場合）
- Allowed Methods：`GET, POST, PATCH, DELETE, OPTIONS`
- Allowed Headers：最低限 `Content-Type, X-EMPLOYEE-TOKEN`（必要なもののみ）
- Credentials：
  - 今回 cookies を使わないなら `false`（不要に true にしない）

---

## Non-Goals（このセッションではやらない）
- 本番向けの厳密な CORS 運用（環境ごとの動的管理、WAF 連携など）
- 認証・権限の本実装
- API の仕様拡張

---

## ルール / 制約（重要）
- 過剰設計禁止（設定を複雑にしない）
- 推測で origin を増やさない（必要なら README に「追加方法」を書く）
- 既存構造の大改造禁止

---

## 変更が想定されるファイル（例）
- `backend/main.go` or `backend/router.go`（Gin middleware 追加）
- `docker-compose.yaml`（必要なら backend に env を追加）
- `README.md`（開発用 CORS 設定の説明追記）

※ 実際のファイル名・構成に合わせて最小限に変更すること。

---

## 検証観点（最低限）
- ブラウザで管理画面を開き、Books 一覧/API がエラーなく動く
- DevTools Network で `OPTIONS http://localhost:8080/admin/books` が成功し、
  レスポンスに `Access-Control-Allow-Origin: http://localhost:3001` が含まれる
- `docker compose up --build` で再現なく動作する

---

## Done Definition（完了条件）
- CORS エラーが解消され、admin front から `/admin/books` が呼べる
- preflight が成功している（OPTIONS が通る）
- 変更が最小限で、README/docs に暫定対応である旨が残っている
