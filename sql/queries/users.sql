-- name: CreateUser :one
Insert INTO users (id, created_at, updated_at, name)
values ($1, $2, $3, $4)
RETURNING *;

-- name: GetUsers :many
SELECT * FROM users
ORDER BY created_at, updated_at;

-- name: GetUser :one
SELECT * FROM users 
Where name = $1 Limit 1;

-- name: DeleteUsers :exec
DELETE FROM users;