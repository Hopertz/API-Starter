-- name: GetUserByEmail :one
SELECT id, created_at, name, email, phone_number, password_hash, activated
FROM users
WHERE email = $1;


-- name: CreateUser :one
INSERT INTO users (name, email, phone_number, password_hash, activated)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, created_at;


-- name: UpdateUser :one
UPDATE users
SET name = $1, email = $2, phone_number = $3, password_hash = $4, activated = $5
WHERE id = $6
RETURNING id, created_at;


-- name: GetHashTokenForUser :one
SELECT users.id, users.created_at,users.email, users.name, users.phone_number, users.password_hash,users.activated
FROM users
INNER JOIN token
ON users.id = token.user_id
WHERE token.hash = $1
AND token.scope = $2
AND token.expiry > $3;