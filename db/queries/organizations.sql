-- name: CreateOrganization :exec
INSERT INTO organizations (id, name, slug, status, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?);

-- name: GetOrganizationByID :one
SELECT id, name, slug, status, created_at, updated_at
FROM organizations
WHERE id = ?;

-- name: GetOrganizationBySlug :one
SELECT id, name, slug, status, created_at, updated_at
FROM organizations
WHERE slug = ?;
