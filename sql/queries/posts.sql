-- name: CreatePost :execrows
INSERT INTO
    posts (id, created_at, updated_at, title, url, description, published_at, feed_id)
    values ($1, $2, $3, $4, $5, $6, $7, $8) ON CONFLICT (url) DO NOTHING;

-- name: GetPostsForUser :many
SELECT p.* FROM posts p
JOIN feed_follows ff ON ff.feed_id = p.feed_id
JOIN feeds f ON f.id = p.feed_id
WHERE ff.user_id = sqlc.arg(user_id)
  AND (sqlc.narg(title)::text IS NULL OR p.title ILIKE '%' || sqlc.narg(title) || '%')
  AND (sqlc.narg(url)::text IS NULL OR p.url ILIKE '%' || sqlc.narg(url) || '%')
  AND (sqlc.narg(feed)::text IS NULL OR f.name ILIKE '%' || sqlc.narg(feed) || '%')
  AND (sqlc.narg(since)::timestamp IS NULL OR p.published_at >= sqlc.narg(since))
  AND (sqlc.narg(before)::timestamp IS NULL OR p.published_at < sqlc.narg(before))
ORDER BY p.published_at DESC NULLS LAST
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: FuzzySearchUserPosts :many
SELECT p.* FROM posts p
JOIN feed_follows ff ON ff.feed_id = p.feed_id
JOIN feeds f ON f.id = p.feed_id
WHERE ff.user_id = sqlc.arg(user_id)
  AND sqlc.arg(title)::text <% p.title 
ORDER BY word_similarity(sqlc.arg(title)::text, p.title)::real DESC, p.published_at DESC NULLS LAST
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off); 

