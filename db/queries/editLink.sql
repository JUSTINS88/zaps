-- name: EditLink :execrows
UPDATE links
SET original_link = $1
WHERE slug = $2 and user_id = $3;