ession 03 — Reservations / Loans（backend実装）

## Goal
backend にて **予約（reservations）** と **貸出（loans）** の最小実装を追加し、社員が予約でき、管理者が承認し、貸出状態と履歴を参照できるようにする。

---

## 前提（Session02まで）
- Book CRUD が動作している
- Employee ルートには `X-EMPLOYEE-TOKEN` 存在チェックの middleware がある（POC）
- OpenAPI / schema.sql / docker compose の土台がある

---

## Deliverables（成果物）

### 1) OpenAPI 更新（openapi.yaml）
以下のエンドポイントを追加/確定する（レスポンスは最小でOK）。

#### Employee（社員向け：認証モック必須）
- `POST /employee/reservations`
  - book_id を指定して予約を作成（status は `pending`）
- `GET /employee/reservations`
  - 自分の予約一覧（POC：ユーザー識別は未確定。今回は「全件」でもよいが、その場合は未決定事項に記載）
- `GET /employee/loans`
  - 自分の貸出一覧（同上：識別未確定なら未決定事項に記載）

#### Admin（管理者向け：認証は未導入のまま）
- `GET /admin/reservations?status=pending`
  - 承認待ち一覧
- `POST /admin/reservations/{id}/approve`
  - 予約を承認し、貸出（loan）を作成する（POCフロー）
- `POST /admin/reservations/{id}/reject`
  - 予約を却下
- `GET /admin/loans`
  - 貸出一覧（履歴確認の最小）

※ 予約→貸出の業務フローは本実装ではない。今回のPOCでは「承認時に loan 作成」で固定する。

---

### 2) DB 定義更新（schema.sql）
以下の要件を満たす（カラムは最小でOK）。

#### reservations
- `id` (PK)
- `book_id` (FK -> books.id)
- `user_id` (FK -> users.id) ※ user テーブル運用が未確定なら後述の未決定事項で扱う
- `status`（`pending/approved/rejected/canceled` のうち今回使うのは最低 `pending/approved/rejected`）
- `created_at`
- `updated_at`

#### loans
- `id` (PK)
- `book_id` (FK -> books.id)
- `user_id` (FK -> users.id)
- `due_date`
- `returned_at`（NULL可）
- `created_at`
- `updated_at`

#### 最小制約（推奨）
- `reservations.status` に CHECK 制約 or enum相当（可能なら）
- `loans.returned_at IS NULL` のレコードが「貸出中」
- （可能なら）同一book_idに対する貸出中の重複を防ぐ方針を検討し、難しければ未決定事項へ

---

### 3) Backend 実装（Go + Gin + sqlc）
- 予約作成（pending）
- 予約の承認/却下（status更新）
- 承認時に loan 作成
- 一覧取得（admin/employee）

#### 認証モックの扱い（重要）
- Employee ルートは引き続き `X-EMPLOYEE-TOKEN` 必須（存在チェックのみ）
- **POCのため token と user_id の紐付けは実装しない**
  - その場合、employee の「自分の一覧」は **絞り込み無し** になり得る
  - その仕様は docs に未決定事項として明記する
- もし user_id が必要で最小の妥協をするなら：
  - `X-EMPLOYEE-ID` を追加で要求する案などがあるが、**勝手に導入しない**
  - 必要なら未決定事項に上げる（本セッションで推測して増やさない）

---

### 4) 動作確認（最低限）
- `docker compose up --build` が通る
- Employee:
  - ヘッダ無しなら 401
  - ヘッダ有りで予約作成が 201/200 相当で成功
- Admin:
  - pending 一覧が取得できる
  - approve で loan が作成される
  - loans 一覧で反映が見える

---

## Non-Goals（このセッションではやらない）
- 返却処理（returned_at 更新）
- 在庫引当・同時予約制御の厳密化
- 認証/認可の本実装（ユーザー同定、権限）
- バッチ（期限超過通知）の実装
- フロント画面実装

---

## ルール / 制約（重要）
- 推測で仕様を増やさない
- 過剰設計禁止
- 既存ファイルの大改造禁止
- 不明点は docs/ARCHITECTURE.md に「未決定事項」として列挙

---

## 未決定事項（docs に必ず追記）
- employee の「自分の予約/貸出」定義（user_id をどう決めるか）
- 予約と在庫・貸出の整合（承認時に stock を減らすか等）
- due_date の決め方（固定日数か、管理者入力か）
- 同一bookへの同時予約・貸出中重複の制御方針
- admin 認証方式（未導入）

---

## Done Definition（完了条件）
- openapi.yaml に reservations/loans の主要エンドポイントが追加されている
- schema.sql が更新され、reservations/loans が作成できる
- backend で予約作成・承認/却下・loan作成・一覧取得が動く（最小）
- employee ルートは `X-EMPLOYEE-TOKEN` 無しで 401 になる
- docs に未決定事項が追記され、推測で埋めていない
