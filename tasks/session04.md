# Session 04 — 管理者向けフロント（frontend-admin）最小実装

## Goal
管理者向け Web アプリ（frontend-admin）で、Book 管理と予約承認の**最低限の操作UI**を実装する。
「動く」「触れる」を優先し、作り込み・デザイン最適化は行わない。

---

## 前提（Session03まで）
- backend にて以下が動作している（もしくは OpenAPI 上で定義済み）
  - Admin: Book CRUD
  - Admin: reservations の pending 一覧
  - Admin: reservation approve / reject
- docker compose で frontend-admin / backend が起動可能
- Admin 認証は未導入（POC）。フロント側もログイン画面は作らない

---

## Deliverables（成果物）

### 1) 画面（最低限）
frontend-admin に以下の画面を用意する（ルーティングは任意。最小でOK）。

#### A. Books 管理
- 一覧表示（タイトル/著者/在庫/ID程度）
- 新規作成フォーム（title/author/stock）
- 編集（stock の更新ができれば最低限OK。可能なら title/author も）
- 削除（確認ダイアログは任意。最低限でOK）

#### B. 予約承認（Reservations）
- pending 一覧表示（reservation id / book id or title / 作成日時 / status）
- approve ボタン
- reject ボタン
- 操作後に一覧が更新される（再取得 or ローカル更新）

---

### 2) API 接続（HTTP クライアント）
- backend の Admin API を呼び出せる
- ベースURLは環境変数で設定できる（例：`VITE_API_BASE_URL`）
- API クライアント層は最小でよい（過剰な抽象化禁止）

---

### 3) エラーハンドリング（最低限）
- API 失敗時に画面上でわかる（alert / inline message どちらでも可）
- 読み込み中の状態が最低限わかる（ボタン disabled など）

---

### 4) 開発導線
- `docker compose up --build` で frontend-admin が起動する
- README に「管理画面のアクセス方法」「環境変数」「開発時の起動」が追記されている（最小でOK）

---

## Non-Goals（このセッションではやらない）
- UI/UX の作り込み（デザイン、細かい導線、リッチなコンポーネント）
- Admin 認証（ログイン画面、トークン管理）
- Employee フロント（session04の対象外）
- OpenAPI クライアント自動生成の導入（必要なら次セッション検討）
- 状態管理ライブラリの導入（Pinia 等は不要。必要なら未決定事項）

---

## ルール / 制約（重要）
- 過剰設計禁止（フォルダ構成の大改造、抽象化しすぎる層分割はしない）
- 仕様を推測で増やさない
- Admin 認証が未導入である前提を崩さない（フロントで独自に認証を足さない）
- 不明点が出たら docs に未決定事項として追記する

---

## 未決定事項（docs に追記）
- Admin 認証方式（いつ・何で・どう実装するか）
- Book 編集の範囲（stock のみか、title/authorも含むか）
- 予約一覧で表示すべき情報（book title 表示のためのJOIN/API拡張方針）
- ページング・検索UIの要否（POCでは不要）

---

## Done Definition（完了条件）
- frontend-admin にて Book の作成/更新/削除ができる
- pending reservations を一覧表示でき、approve/reject が実行できる
- compose で起動し、管理画面にアクセスできる
- API 失敗時に最低限のエラー表示がある
- README が更新されている
- 未決定事項が docs に追記されている（推測で埋めていない）
