-- name: FindUserByID :one
SELECT
    user_id,
    refresh_token,
    refresh_token_expires
FROM
    sessions
WHERE
    user_id = $1;