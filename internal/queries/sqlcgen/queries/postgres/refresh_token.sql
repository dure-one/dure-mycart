-- gate: called by sqlc to generate sqlcgen/postgres/refresh_token.sql.go.
-- Callers: refresh_token_sqlc.go (new). No existing postgres query file for
-- refresh_tokens. Schema: refresh_tokens(id,user_id,role,expires_at,created_at).
-- User: "plan fix error" CI jobs 141346105569 / 141346105596.

-- name: AddRefreshToken :exec
INSERT INTO refresh_tokens (id, user_id, role, expires_at, created_at)
VALUES (sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(role),
        sqlc.arg(expires_at)::bigint, sqlc.arg(created_at)::bigint);

-- name: GetRefreshToken :one
SELECT user_id, role FROM refresh_tokens
WHERE id = sqlc.arg(id) AND expires_at > sqlc.arg(now)::bigint;

-- name: DeleteRefreshToken :exec
DELETE FROM refresh_tokens WHERE id = sqlc.arg(id);

-- name: DeleteRefreshTokensByUser :exec
DELETE FROM refresh_tokens WHERE user_id = sqlc.arg(user_id) AND role = sqlc.arg(role);
