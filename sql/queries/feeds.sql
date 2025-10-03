-- name: CreateFeed :one
INSERT INTO feeds (id, feed_name, created_at, updated_at, url, user_id) VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: GetFeed :many
SELECT * FROM feeds;
