-- name: GetUserLinkHistoryByCreatedAt :many
SELECT 
    slug, original_link, clicks, created_at
FROM links WHERE user_id = $1
ORDER BY created_at DESC
LIMIT 15;

-- name: GetUserLinkHistoryByClicks :many
SELECT 
    slug, original_link, clicks, created_at
FROM links WHERE user_id = $1
ORDER BY clicks DESC 
LIMIT 15;