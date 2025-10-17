-- name: CreateFeed :one
INSERT INTO feeds (id, created_at, updated_at, name, url, user_id)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetFeeds :many
SELECT f.*, u.name as user_name FROM feeds f JOIN users u ON f.user_id = u.id;

-- name: GetFeed :one
SELECT * FROM feeds WHERE url = $1;

-- name: CreateFeedFollow :one
WITH inserted_ff AS (
    INSERT INTO feed_follows (id, created_at, updated_at, user_id, feed_id)
    VALUES ($1, $2, $3, $4, $5)
    RETURNING *
) SELECT inserted_ff.*, f.name AS feed_name, u.name AS user_name
  FROM inserted_ff
    INNER JOIN feeds f ON inserted_ff.feed_id = f.id
    INNER JOIN users u ON inserted_ff.user_id = u.id;

-- name: GetFeedFollowsForUser :many
SELECT u.name AS user_name, ff.*, f.name AS feed_name, f.url AS feed_url
  FROM feed_follows ff
    INNER JOIN feeds f ON ff.feed_id = f.id
    INNER JOIN users u ON ff.user_id = u.id
    WHERE u.id = $1;

-- name: DeleteFeedFollow :exec
DELETE FROM feed_follows WHERE user_id = $1 AND feed_id = $2;

-- name: MarkFeedFetched :one
UPDATE feeds SET last_fetched_at = NOW(), updated_at = NOW() WHERE id = $1 RETURNING *;

-- name: GetNextFeedToFetch :one
SELECT * FROM feeds ORDER BY last_fetched_at ASC NULLS FIRST LIMIT 1;
