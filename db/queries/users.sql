-- name: CreateUser :exec
INSERT INTO users (id, email, full_name, password_hash, status, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: GetUserByEmail :one
SELECT id, email, full_name, password_hash, status, last_login_at, created_at, updated_at
FROM users
WHERE email = ?;

-- name: ListUsersByOrganization :many
SELECT u.id, u.email, u.full_name, u.password_hash, u.status, u.last_login_at, u.created_at, u.updated_at
FROM users u
INNER JOIN organization_memberships om ON om.user_id = u.id
WHERE om.organization_id = ?
ORDER BY u.created_at DESC;
