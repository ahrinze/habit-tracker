SELECT
    user_id,
    password_hash
FROM
    auths
WHERE
    user_id = $1;