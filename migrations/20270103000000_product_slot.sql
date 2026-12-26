-- +goose Up
-- +goose StatementBegin
CREATE TABLE product_slot (
    id         TEXT      PRIMARY KEY NOT NULL,
    product_id TEXT      NOT NULL REFERENCES product(id) ON DELETE CASCADE,
    start_time TEXT      NOT NULL,
    end_time   TEXT      NOT NULL,
    capacity   INTEGER   NOT NULL DEFAULT 1,
    created    TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_product_slot_product_id ON product_slot(product_id);
CREATE INDEX idx_product_slot_start_time ON product_slot(start_time);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_product_slot_start_time;
DROP INDEX IF EXISTS idx_product_slot_product_id;
DROP TABLE IF EXISTS product_slot;
-- +goose StatementEnd
