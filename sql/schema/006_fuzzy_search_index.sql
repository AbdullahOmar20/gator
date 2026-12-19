-- +goose Up
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE INDEX post_title_trgm_idx on posts USING GIN (title gin_trgm_ops);

-- +goose Down
DROP EXTENSION IF EXISTS pg_trgm;
DrOP INDEX post_title_trgm_idx;