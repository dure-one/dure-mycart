-- +goose Up
-- +goose StatementBegin
-- Replace short cs_krp_* IDs with exactly-15-char IDs required by route constraint <len(15)>.
DELETE FROM category_system WHERE id IN (
  'cs_krp_courier','cs_krp_develop','cs_krp_food','cs_krp_freight',
  'cs_krp_lodging','cs_krp_moving','cs_krp_publishing','cs_krp_taxi'
);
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
DELETE FROM category_system WHERE id IN (
  'krp_courier_001','krp_develop_001','krp_food_sys001','krp_freight_001',
  'krp_lodging_001','krp_moving_0001','krp_publish_001','krp_taxi_sys001'
);
-- +goose StatementEnd
