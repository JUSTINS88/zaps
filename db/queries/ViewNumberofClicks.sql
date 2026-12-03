-- name: GetNumberOfClicks :one
SELECT original_link, slug, clicks, created_at FROM links
WHERE slug = $1
AND (user_id = $2 OR user_id IS NULL);