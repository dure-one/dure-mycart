-- +goose Up
-- +goose StatementBegin
ALTER TABLE product ADD COLUMN schedule_config TEXT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE product DROP COLUMN schedule_config;
-- +goose StatementEnd
