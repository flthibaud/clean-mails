-- name: CreateAccount :one
INSERT INTO accounts (provider, email, token_blob, scopes)
VALUES (?, ?, ?, ?)
RETURNING *;

-- name: GetAccount :one
SELECT * FROM accounts WHERE id = ?;

-- name: ListAccounts :many
SELECT * FROM accounts ORDER BY created_at;

-- name: UpdateAccountToken :exec
UPDATE accounts SET token_blob = ?, scopes = ? WHERE id = ?;

-- name: DeleteAccount :exec
DELETE FROM accounts WHERE id = ?;
