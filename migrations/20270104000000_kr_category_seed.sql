-- +goose Up
-- +goose StatementBegin
INSERT INTO category_system (id, name, is_shopify) VALUES
  ('krp_courier_001', 'KRP 늘찬배달업',    FALSE),
  ('krp_develop_001', 'KRP 소프트웨어개발', FALSE),
  ('krp_food_sys001', 'KRP 요식업',        FALSE),
  ('krp_freight_001', 'KRP 화물업',        FALSE),
  ('krp_lodging_001', 'KRP 숙박업',        FALSE),
  ('krp_moving_0001', 'KRP 이사업',        FALSE),
  ('krp_publish_001', 'KRP 출판업',        FALSE),
  ('krp_taxi_sys001', 'KRP 택시업',        FALSE)
ON CONFLICT (id) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM category_system WHERE id LIKE 'krp_%';
-- +goose StatementEnd
