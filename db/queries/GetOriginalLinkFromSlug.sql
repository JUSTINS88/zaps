-- name: GetOriginalLinkFromSlug :one
SELECT original_link, expiration_time FROM links
WHERE slug = $1 AND (expiration_time IS NULL OR expiration_time > NOW());