ession 05 — 社員向けフロント（frontend-employee）最小実装

## Goal
社員向け Web アプリ（frontend-employee）で、書籍検索・予約・自分の貸出履歴確認の**最低限の操作UI**を実装する。
POCのため、認証は `X-EMPLOYEE-TOKEN` ヘッダ存在チェックのみ（token管理の作り込みはしない）。

---

## 前提（Session03まで）
- backend にて以下が動作している（もしくは OpenAPI 上で定義済み）
  - Employee: `GET /employee/books`（検索/一覧）
  - Employee: `GET /employee/books/{id}`（詳細）※未実装なら省略可（未決定事項へ）
  - Employee: `POST /employee/reservations`（予約作成）
  - Employee: `GET /employee/loans`（貸出一覧）
- Employee ルートは `X-EMPLOYEE-TOKEN` 必須（存在チェック）
- docker compose で frontend-employee / backend が起動可能
- 「自分の履歴」の user 同定は未確定の可能性あり（その場合は UI 表現を最小にし、未決定事項へ）

---

## Deliverables（成果物）

### 1) 画面（最低限）
frontend-employee に以下の画面/機能を用意する（ルーティングは任意。最小でOK）。

#### A. 書籍検索 / 一覧
- 書籍一覧表示（タイトル/著者/在庫/ID程度）
- 検索入力（title/author の部分一致など）
  - backend 側が未対応ならフロント側フィルタでもよい（ただし未決定事項へ明記）
- 各書籍に「予約」ボタン

#### B. 予約実行
- `POST /employee/reservations` を呼び出して予約を作成できる
- 成功したら簡単な通知（alert / message）を表示

#### C. 貸出履歴（Loans）
- `GET /employee/loans` の結果を一覧表示
  - book_id / due_date / returned_at（最小）
  - 可能なら book title も表示（APIが未提供なら無理にJOINしない）

※ 「自分の予約一覧」が API として用意されている場合は、任意で追加してよい。
ただし、未実装なら本セッションの必須にはしない。

---

### 2) 認証モック（フロント側の扱い）
POCとして次のどちらかで実装する（どちらを採用したか README に明記）：

- **方式A（推奨：最小）**：固定トークンを env で注入し、全リクエストに付与  
  - 例：`VITE_EMPLOYEE_TOKEN=devtoken`
- **方式B（簡易UI）**：画面上の入力欄で token を入れ、LocalStorage に保存して付与

禁止：
- ログイン画面の作り込み
- トークンの検証・ユーザー同定の実装（backend側含む）

---

### 3) API 接続（HTTP クライアント）
- backend の Employee API を呼び出せる
- ベースURLは環境変数で設定（例：`VITE_API_BASE_URL`）
- すべての Employee API リクエストに `X-EMPLOYEE-TOKEN` を付与する

---

### 4) エラーハンドリング（最低限）
- API 失敗時に画面上でわかる（alert / inline message）
- 401 の場合は「トークンが必要」程度の表示が出る（最小でOK）
- 読み込み中の状態が最低限わかる（ボタン disabled 等）

---

### 5) 開発導線
- `docker compose up --build` で frontend-employee が起動する
- README に「社員画面のアクセス方法」「環境変数」「トークンの入れ方」が追記されている（最小でOK）

---

## Non-Goals（このセッションではやらない）
- UI/UX の作り込み（デザイン、ページング、詳細な検索UI）
- 本認証（ログイン、SSO、JWT、ユーザー同定）
- Employee の予約一覧/キャンセル等の拡張（必要なら次セッション）
- 状態管理ライブラリ導入（Pinia等は不要）
- OpenAPI クライアント自動生成導入（必要なら次セッション検討）

---

## ルール / 制約（重要）
- 過剰設計禁止（層の分割・抽象化のしすぎ禁止）
- 仕様を推測で増やさない
- 「自分の履歴」が厳密に実現できない場合は、推測で作らず docs に未決定事項として残す
- 不明点は docs に追記する

---

## 未決定事項（docs に追記）
- Employee の user 同定方針（token と user の紐付けをどうするか）
- 「自分の予約一覧」や「予約キャンセル」の要否
- 検索条件の仕様（backendでやるか、フロントで一時対応か）
- book title を loans/reservations で表示する方法（API拡張/JOIN方針）

---

## Done Definition（完了条件）
- frontend-employee で書籍一覧が表示できる
- 予約が実行でき、成功/失敗がわかる
- 貸出履歴（loans）が表示できる
- Employee API 呼び出しに `X-EMPLOYEE-TOKEN` が付与されている
- compose で起動し、社員画面にアクセスできる
- README が更新されている
- 未決定事項が docs に追記されている（推測で埋めていない）
