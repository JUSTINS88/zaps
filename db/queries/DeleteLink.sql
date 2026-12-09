-- name: DeleteExpiredLink :exec
DELETE FROM links
WHERE user_id is NULL AND expiration_time IS NOT NULL AND expiration_time < NOW() - INTERVAL '30 days';