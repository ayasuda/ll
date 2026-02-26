-- 社内図書貸出システム スキーマ定義
-- session01: 最小テーブル定義
-- session03: reservations/loans に updated_at 追加、user_id nullable化（user識別方式が未決定のためPOC対応）

CREATE TABLE IF NOT EXISTS users (
    id         BIGSERIAL    PRIMARY KEY,
    name       VARCHAR(255) NOT NULL,
    email      VARCHAR(255) NOT NULL UNIQUE,
    role       VARCHAR(50)  NOT NULL CHECK (role IN ('admin', 'employee')),
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS books (
    id         BIGSERIAL    PRIMARY KEY,
    title      VARCHAR(500) NOT NULL,
    author     VARCHAR(255) NOT NULL,
    stock      INTEGER      NOT NULL DEFAULT 0 CHECK (stock >= 0),
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS reservations (
    id         BIGSERIAL    PRIMARY KEY,
    book_id    BIGINT       NOT NULL REFERENCES books(id),
    -- user_id は未決定（POC）: 認証方式確定後にNOT NULL制約を追加する
    user_id    BIGINT       REFERENCES users(id),
    status     VARCHAR(50)  NOT NULL DEFAULT 'pending'
                            CHECK (status IN ('pending', 'approved', 'rejected', 'canceled')),
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS loans (
    id          BIGSERIAL    PRIMARY KEY,
    book_id     BIGINT       NOT NULL REFERENCES books(id),
    -- user_id は未決定（POC）: 認証方式確定後にNOT NULL制約を追加する
    user_id     BIGINT       REFERENCES users(id),
    due_date    DATE         NOT NULL,
    returned_at TIMESTAMPTZ,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- インデックス（最低限）
CREATE INDEX IF NOT EXISTS idx_reservations_book_id ON reservations(book_id);
CREATE INDEX IF NOT EXISTS idx_reservations_user_id ON reservations(user_id);
CREATE INDEX IF NOT EXISTS idx_reservations_status  ON reservations(status);
CREATE INDEX IF NOT EXISTS idx_loans_book_id        ON loans(book_id);
CREATE INDEX IF NOT EXISTS idx_loans_user_id        ON loans(user_id);
CREATE INDEX IF NOT EXISTS idx_loans_due_date       ON loans(due_date);
CREATE INDEX IF NOT EXISTS idx_loans_returned_at    ON loans(returned_at);
