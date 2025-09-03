-- +goose Up
-- +goose StatementBegin
ALTER TABLE image_metadata ADD COLUMN bg_hex_color VARCHAR(7);
ALTER TABLE image_metadata ADD COLUMN height INT;
ALTER TABLE image_metadata ADD COLUMN width INT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE image_metadata DROP COLUMN bg_hex_color;
ALTER TABLE image_metadata DROP COLUMN height;
ALTER TABLE image_metadata DROP COLUMN width;
-- +goose StatementEnd
