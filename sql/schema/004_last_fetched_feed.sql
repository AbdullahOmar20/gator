-- +goose Up
Alter table feeds
add last_fetched_at TIMESTAMP;

-- +goose Down
Alter TABLE feeds remove last_fetched_at;