-- name: CreateAuthProfile :exec
INSERT INTO reservena.users (id, display_name) VALUES (sqlc.arg(id), 'ReserveNa member')
ON CONFLICT (id) DO NOTHING;

-- name: GetAuthProfile :one
SELECT id, display_name, status FROM reservena.users WHERE id = sqlc.arg(id);

-- name: ListPlatformCapabilities :many
SELECT capability FROM reservena.platform_grants WHERE user_id = sqlc.arg(user_id) ORDER BY capability;

-- name: ListAuthMemberships :many
SELECT business_id, user_id, business_name, role, can_review_payments
FROM reservena.auth_memberships WHERE user_id = sqlc.arg(user_id)
ORDER BY business_name, business_id;

-- name: GetAuthMembership :one
SELECT business_id, user_id, business_name, role, can_review_payments
FROM reservena.auth_memberships WHERE user_id = sqlc.arg(user_id) AND business_id = sqlc.arg(business_id);
