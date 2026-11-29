-- gate: called by sqlc tool to generate sqlcgen/sqlite/refresh_token.sql.go.
-- No existing file serves these queries; refresh_tokens table defined in
-- migrations/20261128000000_refresh_tokens.sql and schema/sqlite.sql.
-- Reads/writes: refresh_tokens(id, user_id, role, expires_at, created_at).
-- User instruction: "plan fix error" — port refresh_token.go to sqlc so
-- TestSQLCCoverage passes (CI jobs 141346105569, 141346105596).

-- name: AddRefreshToken :exec
INSERT INTO refresh_tokens (id, user_id, role, expires_at, created_at)
VALUES (sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(role),
        CAST(sqlc.arg(expires_at) AS INTEGER), CAST(sqlc.arg(created_at) AS INTEGER));

-- name: GetRefreshToken :one
SELECT user_id, role FROM refresh_tokens
WHERE id = sqlc.arg(id) AND expires_at > CAST(sqlc.arg(now) AS INTEGER);

-- name: DeleteRefreshToken :exec
DELETE FROM refresh_tokens WHERE id = sqlc.arg(id);

-- name: DeleteRefreshTokensByUser :exec
DELETE FROM refresh_tokens WHERE user_id = sqlc.arg(user_id) AND role = sqlc.arg(role);
