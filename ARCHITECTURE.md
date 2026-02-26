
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

## session03 時点

- **employee の自分の予約/貸出（user_id 識別）**: `X-EMPLOYEE-TOKEN` から user_id への紐付けは未実装（POC）。`GET /employee/reservations` と `GET /employee/loans` は現状「全件返却」。認証方式が確定した後に絞り込みを実装する。
- **予約作成時の user_id**: 認証方式が未確定のため、`POST /employee/reservations` では `user_id` を NULL で登録する（POC）。`reservations.user_id` と `loans.user_id` カラムは nullable にして対応。認証確定後に NOT NULL 制約を追加する。
- **due_date の決め方**: 承認時に生成する loan の `due_date` は、現在「承認日 + 14日」を仮固定としている。固定日数か管理者入力かは別セッションで決定する。
- **同一 book への同時予約・貸出中重複の制御**: 在庫（stock）と予約/貸出の整合性チェック（承認時に貸出中の重複防止など）は本セッション対象外。別セッションで業務ルールを確定後に実装する。
- **admin 認証方式**: 引き続き未実装（POC）。別セッションで決定する。

## session04 時点

- **Admin 認証方式**: session04 でも引き続き未実装（POC）。フロント側にログイン画面・トークン管理は実装しない。JWT / API キー / セッション等の方式は別セッションで決定する。
- **Book 編集の範囲**: session04 では title / author / stock すべてを編集可能として実装した。ただし、フィールドの追加・バリデーションルールの詳細は別セッションで検討する。
- **予約一覧の book title 表示**: 現状は `bookId` のみ表示（book title の JOIN / API 拡張は未実施）。book title を表示するには API 拡張か別途 GET /admin/books/{id} 呼び出しが必要。方針は別セッションで決定する。
- **ページング・検索 UI**: POC のため未実装。一覧が増大した場合の対応方針（クライアントフィルタ or サーバーサイドページング）は別セッションで決定する。
- **状態管理ライブラリ（Pinia 等）**: session04 では Vue の `ref` のみで完結。複数コンポーネント間で共有状態が必要になった場合の導入判断は別セッションで行う。
- **frontend-admin の .env.example**: ローカル開発用の `.env.example` テンプレートは未作成。開発者への共有方法（README 記載 vs ファイル提供）は別セッションで決定する。

## session05 時点

- **書籍検索の実装方針**: `GET /employee/books` はサーバーサイド検索パラメータ未対応のため、session05 ではフロント側でタイトル/著者フィルタを実装した（クライアントフィルタで一時対応）。書籍数が増大した場合はサーバーサイド検索の実装が必要。方針は別セッションで決定する。
- **employee の user 同定方針**: `X-EMPLOYEE-TOKEN` から user_id への紐付けは未実装（POC）。`GET /employee/loans` は現状「全件返却」のため、「自分の貸出履歴」を正確に表示できない。認証方式が確定した後に絞り込みを実装する。
- **「自分の予約一覧」の要否**: `GET /employee/reservations` は OpenAPI に定義済みだが、session05 では UI に含めていない（非必須とした）。必要な場合は次セッションで追加する。
- **予約キャンセル機能**: session05 対象外。業務ルール（キャンセル可能期間・条件等）が未決定のため、別セッションで検討する。
- **貸出履歴の book title 表示**: `GET /employee/loans` のレスポンスには `bookId` のみ含まれる。book title を表示するには `/employee/books/{bookId}` を逐次呼び出すか API を拡張する必要がある。方針は別セッションで決定する。
- **employee トークンの管理方式**: session05 では方式A（環境変数 `VITE_EMPLOYEE_TOKEN` に固定トークンを注入）を採用。本認証（JWT / ログイン画面 / ユーザー同定）は別セッションで決定する。

