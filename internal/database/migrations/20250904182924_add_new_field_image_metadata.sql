-- +goose Up
-- +goose StatementBegin
ALTER TABLE image_metadata ADD COLUMN perception_hash BIT(256);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE image_metadata DROP COLUMN perception_hash;
-- +goose StatementEnd
