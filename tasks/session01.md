# Session 01 — 大枠の設計（起動できる骨格をそろえる）

## Goal（このセッションのゴール）
アプリ実装に入る前に、開発を開始できる「土台」を作る。

具体的には次を **一通りそろえる**：

- docker-compose.yaml（全コンポーネントが起動できる構成）
- openapi.yaml（主要APIの骨組み）
- DB 定義（schema.sql：最低限のテーブル定義）
- 必要となるフレームワーク／ツールのインストール（プロジェクト内のセットアップ導線）
- ヘルスチェック（compose / 各サービスの生存確認手段）

---

## Deliverables（成果物）
以下のファイル／成果が作成されていること。

### Compose / Infra
- `docker-compose.yaml`（または `docker-compose.yml`）
  - postgres
  - backend
  - frontend-admin
  - frontend-employee
  - batch（定期実行は後でも良いが、起動確認できる形）
- `.env.example`（必要な環境変数の雛形。値はダミーでOK）
- `README.md` の起動手順が更新されている（compose起動が手順として成立）

### API
- `openapi.yaml`
  - 管理者API（図書登録、在庫更新、貸出履歴、予約承認）
  - 社員API（検索、予約、自分の貸出履歴）
  - healthcheck（例：`GET /healthz`）

### DB
- `schema.sql`
  - `books`
  - `users`
  - `reservations`
  - `loans`
  - 最低限の主キー、外部キー、インデックス方針（必要最低限）

### Tooling / Setup
- backend: Go + Gin + OpenAPI + oapi-codegen + sqlc を導入し、生成を回せる導線（Makefile or script or README手順）
- batch: Python 実行環境（依存管理方式は未決定なら明記）
- frontend: Vue.js の雛形（起動確認できるレベル。画面実装は不要）

### Health Check
- compose レベルで起動確認できる（`docker compose up` で全サービスが落ちない）
- backend の `/healthz` が疎通できる
- DB へ接続できる（backend/batchのどちらかで確認できればOK）
- （可能なら）compose の `healthcheck:` で DB/Backend のヘルス定義

---

## Non-Goals（このセッションではやらない）
- 画面の実装（Vueのページ作り込み）
- 認証・認可の実装（方式の決定は別セッションでも可）
- APIの完全仕様（項目の詰め・エラーレスポンスの厳密化）
- ビジネスロジック実装（貸出・承認フローの詳細）
- バッチの実際の定期実行（動く雛形でOK）

---

## 作業ステップ（推奨）
1. ディレクトリ骨格作成（frontend-admin / frontend-employee / backend / batch / docs / tasks）
2. `schema.sql` を先に確定（最小テーブル）
3. `openapi.yaml` を骨組みで定義（CRUDの粒度は必要最低限）
4. backend のツールチェーン導入（oapi-codegen / sqlc の導線）
5. docker-compose で DB → backend → frontends → batch の順に起動できるようにする
6. healthcheck（/healthz & compose healthcheck）を用意
7. README を「起動できる手順」へ更新

---

## Done Definition（完了条件）
- `docker compose up --build` が通り、全サービスが起動状態を維持する
- `openapi.yaml` が存在し、主要ユースケースのエンドポイントが定義されている
- `schema.sql` が存在し、最小のデータモデルが定義されている
- backend のコード生成（oapi-codegen/sqlc）が手順として成立している（CI不要、ローカル手順でOK）
- `/healthz` で backend の生存確認ができる
- 未決定事項が docs に列挙され、推測で埋めていない

---

## 未決定事項（このセッションで確定できなければ docs に残す）
- 認証方式（セッション/トークン/SSOなど）
- 予約→貸出の業務フロー（承認後に自動でloan生成するか等）
- 在庫（stock）の厳密な扱い（予約時に引き当てるか、承認時か）
- batch の依存管理（pip/poetry/uvなど）
- migrations の運用（schema.sqlをどう適用するか：手動/ツール導入）

---

## Notes
- 過剰設計禁止：このセッションの狙いは「走り出せる骨格」
- 迷ったら “最小で動く” を優先し、拡張は次セッションへ送る
