-- sqlc クエリ定義（最小スタブ）
-- make generate-db で internal/db/ に Go コードが生成される

-- name: ListBooks :many
SELECT id, title, author, stock, created_at, updated_at
FROM books
ORDER BY id;

-- name: GetBook :one
SELECT id, title, author, stock, created_at, updated_at
FROM books
WHERE id = $1;

-- name: CreateBook :one
INSERT INTO books (title, author, stock)
VALUES ($1, $2, $3)
RETURNING id, title, author, stock, created_at, updated_at;

-- name: UpdateBook :one
UPDATE books
SET title = $2, author = $3, stock = $4, updated_at = NOW()
WHERE id = $1
RETURNING id, title, author, stock, created_at, updated_at;

-- name: DeleteBook :exec
DELETE FROM books WHERE id = $1;
