-- name: CreateInvitation :exec
INSERT INTO invitations (id, organization_id, email, role, token_hash, invited_by, expires_at, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetInvitationByTokenHash :one
SELECT id, organization_id, email, role, token_hash, invited_by, expires_at, accepted_at, created_at
FROM invitations
WHERE token_hash = ?;

-- name: MarkInvitationAccepted :exec
UPDATE invitations
SET accepted_at = ?
WHERE id = ?;
