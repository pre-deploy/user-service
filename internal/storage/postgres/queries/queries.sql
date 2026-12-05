-- name: CreateUser :one
INSERT INTO users (username)
VALUES ($1)
RETURNING *;

-- name: GetUserByID :one
SELECT *
FROM users
WHERE id = $1;

-- name: ListUsersByCursor :many
SELECT *
FROM users
WHERE id > $1
ORDER BY id ASC
LIMIT 25;