-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS hidden_category (
  category_id TEXT NOT NULL PRIMARY KEY
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS hidden_category;
-- +goose StatementEnd
