-- +goose Up
CREATE TABLE
    likes (
        id uuid Primary key,
        created_at timestamp NOT NULL,
        post_id uuid NOT NULL REFERENCES posts ON DELETE CASCADE,
        user_id uuid NOT NULL REFERENCES users ON DELETE CASCADE,
        UNIQUE (post_id, user_id)
    );

-- +goose Down
DROP TABLE likes;