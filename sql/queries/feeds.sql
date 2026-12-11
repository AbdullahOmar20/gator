-- name: CreateFeed :one 
INSERT INTO
    feeds (id, created_at, updated_at, name, url, user_id)
    values ($1, $2, $3, $4, $5, $6) 
    RETURNING *;

-- name: GetAllFeeds :many
Select
    f.id,
    f.created_at,
    f.updated_at,
    f.name,
    f.url,
    u.name as created_by
from
    feeds f
    left join users u on f.user_id = u.id;