-- +goose Up
CREATE TABLE
    bookmarks (
        id uuid PRIMARY KEY,
        created_at TIMESTAMP NOT NULL,
        post_id uuid NOT NULL REFERENCES posts ON DELETE CASCADE,
        user_id uuid NOT NULL REFERENCES users ON DELETE CASCADE,
        UNIQUE (post_id, user_id)
    );

-- +goose Down
DROP TABLE bookmarks;