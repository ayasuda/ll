
# 全体アーキテクチャ

## 目的

社内図書の貸出管理を行う Web アプリケーション。

---

# コンポーネント構成

## 1. frontend-admin
管理者向け UI

責務：
- 図書登録
- 在庫数編集
- 貸出履歴確認
- 予約承認

## 2. frontend-employee
社員向け UI

責務：
- 書籍検索
- 予約
- 自分の貸出履歴確認

## 3. backend
共通APIサーバ

責務：
- 認証（方式未決定）
- 書籍管理
- 予約管理
- 貸出管理
- データ永続化

## 4. batch
1日1回実行

責務：
- 返却期限超過者の抽出
- リマインド処理（メールはログ出力で代替）

---

# データモデル（概要）

## Book
- id
- title
- author
- stock
- created_at
- updated_at

## User
- id
- name
- role（admin / employee）
- email

## Reservation
- id
- book_id
- user_id
- status（pending / approved / rejected）
- created_at

## Loan
- id
- book_id
- user_id
- due_date
- returned_at

※ スキーマ詳細は未定

---

# API責務（概要）

- 書籍CRUD（管理者）
- 書籍検索（社員）
- 予約作成（社員）
- 予約承認（管理者）
- 貸出履歴取得

※ エンドポイント詳細は未決定

---

# バッチ責務

- due_date < 今日
- returned_at IS NULL
- 対象ユーザー抽出
- ログ出力

---

# コンポーネント境界ルール

- frontend は backend API のみを参照
- batch は DB を直接参照
- frontend 間の直接通信は禁止
- backend は batch を呼び出さない

---

# 未決定事項

## session01 時点

- **認証方式**: セッション / JWT / SSO など。別セッションで決定する。
- **予約→貸出の業務フロー**: 承認後に自動で `loans` レコードを生成するか、管理者が別途操作するか未定。
- **在庫（stock）の引き当てタイミング**: 予約時か承認時かで在庫数の扱いが変わる。別セッションで決定する。
- **batch の依存管理**: session01 では `pip + requirements.txt` を採用。`poetry` / `uv` への移行は別セッションで検討。
- **DB マイグレーション方法**: session01 では `initdb` で `schema.sql` を初回適用するのみ。`golang-migrate` / `goose` 等のツール導入は未定。
- **OpenAPI 認証スキーム**: `securitySchemes` は未定義。認証方式が決まった後に追記する。
- **ロール管理の詳細**: `users.role` の値は `admin` / `employee` のみ。中間ロールや権限テーブルの必要性は未決定。
- **メール送信**: バッチではログ出力で代替。実際のメール配信基盤は未定。

## session02 時点

- **Admin 認証方式**: session02 では管理者向けAPIに認証を実装しない（POC）。JWT / APIキー / セッション等の方式は別セッションで決定する。
- **書籍検索条件の詳細**: `GET /employee/books` は現在全件取得のみ。タイトル/著者による部分一致・ページング・ソート等の要件は未決定。別セッションで定義する。
- **stock の厳密ルール**: 貸出・予約との整合（貸出中は stock を減らすか等）は session02 対象外。業務フロー確定後に実装する。

