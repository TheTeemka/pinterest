-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS image_metadata (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id),
    key TEXT NOT NULL, 
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE 
);

CREATE INDEX IF NOT EXISTS idx_image_metadata_key ON image_metadata(key); 
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_image_metadata_key;
DROP TABLE IF EXISTS image_metadata;
-- +goose StatementEnd
