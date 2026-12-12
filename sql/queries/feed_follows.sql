-- name: CreateFeedFollow :many
WITH
    inserted_feed_follow AS (
        INSERT INTO
            feed_follows (id, created_at, updated_at, user_id, feed_id)
        values
            ($1, $2, $3, $4, $5)
        RETURNING *
    )

Select inserted_feed_follow.*,
    feeds.name as feed_name,
    users.name as user_name
FROM inserted_feed_follow 
INNER JOIN feeds on feeds.id = inserted_feed_follow.feed_id
INNER JOIN users on users.id = inserted_feed_follow.user_id;


-- name: GetFeedFollowsForUser :many
SELECT f.name as feed_name, u.name as user_name from feed_follows ff
INNER JOIN feeds f on f.id = ff.feed_id 
INNER JOIN users u on u.id = ff.user_id
WHERE u.name = $1; 

-- name: DeleteFeedFollow :exec
DELETE FROM feed_follows WHERE feed_id = $1 and user_id = $2;