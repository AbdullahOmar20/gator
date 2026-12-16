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

-- name: GetFeedByUrl :one
Select * from feeds WHERE url = $1
LIMIT 1;

-- name: GetFeedById :one
Select * from feeds WHERE id = $1
LIMIT 1;

-- name: ClaimNextNFeeds :many
UPDATE feeds SET last_fetched_at = current_timestamp, updated_at = current_timestamp 
WHERE id in (SELECT 
    f.id 
from 
    feed_follows ff
    INNER JOIN feeds f on f.id = ff.feed_id 
    INNER JOIN users u on u.id = ff.user_id
WHERE 
    u.name = $1
ORDER BY 
    last_fetched_at NULLS FIRST LIMIT $2
FOR UPDATE OF f SKIP LOCKED) RETURNING *;

-- name: GetNextFeedToFetch :one
SELECT 
    f.* 
from 
    feed_follows ff
    INNER JOIN feeds f on f.id = ff.feed_id 
    INNER JOIN users u on u.id = ff.user_id
WHERE 
    u.name = $1
ORDER BY 
    last_fetched_at NULLS FIRST LIMIT 1;