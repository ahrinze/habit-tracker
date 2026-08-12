-- name: FindUserByUsername :one
SELECT
    id,
    username,
    created_at,
    updated_at
FROM
    users
WHERE
    username = $1;