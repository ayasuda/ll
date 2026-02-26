# Session 06 — バグ修正（docker compose up で動く状態へ）

## Goal
`docker compose up --build` を実行して、少なくとも DB(PostgreSQL) を含む全サービスが起動状態を維持するように修正する。
現状は PostgreSQL が起動失敗しているため、原因をログから特定し、最小限の修正で起動させる。

---

## Deliverables（成果物）
- `docker compose up --build` が通る（少なくとも postgres が healthy / running）
- PostgreSQL 起動失敗の根本原因が README に記録されている（再発防止のメモ）
- 必要なら `docker-compose.yaml` / `.env.example` / DB volume / init スクリプト等の最小修正
- （可能なら）postgres / backend に `healthcheck` を追加し、依存関係を安定化

---

## 作業手順（必ずこの順で）
1. `docker compose up` のログで postgres のエラー全文を確認（最優先）
2. 原因をカテゴリ分け（env不足 / 既存volume破損 / ポート競合 / initスクリプト失敗 / 権限）
3. “最小の変更” で修正（過剰設計禁止）
4. `docker compose down -v` が必要かどうかを判断し、必要なら README に明記（データ消える注意書き）
5. 再度 `docker compose up --build` で確認

---

## よくある原因と優先度（上から潰す）
- 必須環境変数不足（POSTGRES_PASSWORD など）
- 既存 volume の破損・不整合（過去の init が残っている）
- init SQL がエラーで落ちている（schema.sql の文法/順序/権限）
- ホスト側ポート競合（5432 が既に使用中）
- bind mount の権限問題（Linux系で多い）

---

## Done Definition（完了条件）
- postgres が起動し続ける（再起動ループしない）
- backend が起動し、/healthz が叩ける（可能なら）
- 修正内容と原因が README に1段落で残っている
