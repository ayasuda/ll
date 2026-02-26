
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

- 認証方式
- OpenAPI 設計方針
- DB マイグレーション方法
- 在庫管理の詳細仕様
- 予約と貸出の関係（自動貸出か承認後貸出か）
- メール送信の将来設計
- ロール管理の詳細

