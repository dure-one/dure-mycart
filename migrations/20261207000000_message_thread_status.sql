-- +goose Up
-- +goose StatementBegin
ALTER TABLE message_thread ADD COLUMN status TEXT NOT NULL DEFAULT 'open';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- SQLite <3.35 has no DROP COLUMN; status column is benign to leave
SELECT 1;
-- +goose StatementEnd
