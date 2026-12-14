-- +goose Up
CREATE TABLE
    posts (
        id uuid Primary Key,
        created_at TIMESTAMP NOT Null,
        updated_at TIMESTAMP NOT Null,
        title text NOT NULL,
        url text NOT NULL unique,
        description text,
        published_at TIMESTAMP,
        feed_id uuid NOT NULL REFERENCES feeds ON DELETE CASCADE
    );

-- +goose Down
DrOP TABLE posts;