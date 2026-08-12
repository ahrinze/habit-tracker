SELECT
    user_id,
    password_hash
FROM
    auth
WHERE
    user_id = $id