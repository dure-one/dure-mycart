-- +goose Up
-- +goose StatementBegin
-- OAuth provider configurations stored as a JSON array in the setting table.
-- Empty array on fresh install; operator adds providers through admin.
INSERT INTO setting VALUES ('oauthproviders01', 'oauth_providers', '[]')
	ON CONFLICT (key) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM setting WHERE key = 'oauth_providers';
-- +goose StatementEnd
