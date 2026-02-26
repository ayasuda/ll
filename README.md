# 社内図書貸出アプリ

## 概要

会社内の図書を社員が借りるためのアプリケーション。

- 管理者向け Web アプリ
- 社員向け Web アプリ
- 共通バックエンド
- 期限超過リマインド用バッチ

---

# システム構成

- frontend-admin（Vue.js）
- frontend-employee（Vue.js）
- backend（Go + Gin + OpenAPI + oapi-codegen + sqlc + PostgreSQL）
- batch（Python）
- database（PostgreSQL）

すべて docker compose で起動する。

---

# 起動方法

```bash
docker compose up --build
```

--

# ディレクトリ構成（予定）
.
├── CLAUDE.md
├── README.md
├── docs/
│   ├── ARCHITECTURE.md
│   └── components/
├── tasks/
├── frontend-admin/
├── frontend-employee/
├── backend/
├── batch/
└── docker-compose.yml

# 開発フロー（Claude Code前提）

1. tasks/sessionN.md を作成
2. main からブランチ作成
3. Claude にタスクを実行させる
4. PR単位でレビュー


# 現在のステータス

- [ ] 設計初期段階
- [ ] 実装未着手
