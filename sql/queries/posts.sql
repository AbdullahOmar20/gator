-- name: CreatePost :exec
INSERT INTO
    posts (id, created_at, updated_at, title, url, description, published_at, feed_id)
    values ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: GetPostsForUser :many
Select p.* from posts p
inner join feeds f on p.feed_id = f.id 
inner join feed_follows ff on ff.feed_id = f.id
inner join users u on ff.user_id = u.id
where u.name = $1
Order By p.published_at DESC
LIMIT $2 OFFSET $3;