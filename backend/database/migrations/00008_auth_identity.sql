-- +goose Up
-- The owner-backed view projects only the authenticated subject's active memberships.
-- Its scope is set by Go after token verification on the same transaction.
CREATE VIEW reservena.auth_memberships WITH (security_barrier = true) AS
SELECT m.business_id, m.user_id, b.name AS business_name, m.role, m.can_review_payments
FROM reservena.business_memberships AS m
JOIN reservena.businesses AS b ON b.id = m.business_id
JOIN reservena.users AS u ON u.id = m.user_id
WHERE m.user_id = nullif(current_setting('reservena.user_id', true), '')::uuid
  AND m.status = 'active' AND u.status = 'active';
REVOKE ALL ON reservena.auth_memberships FROM PUBLIC;
GRANT SELECT ON reservena.auth_memberships TO reservena_runtime;

CREATE POLICY profile_self_read ON reservena.users FOR SELECT TO reservena_runtime
USING (id = nullif(current_setting('reservena.user_id', true), '')::uuid);
CREATE POLICY profile_self_create ON reservena.users FOR INSERT TO reservena_runtime
WITH CHECK (id = nullif(current_setting('reservena.user_id', true), '')::uuid
    AND status = 'active' AND display_name = 'ReserveNa member');
GRANT SELECT (id, display_name, status), INSERT (id, display_name)
ON reservena.users TO reservena_runtime;

CREATE POLICY grant_self_read ON reservena.platform_grants FOR SELECT TO reservena_runtime
USING (user_id = nullif(current_setting('reservena.user_id', true), '')::uuid
    AND revoked_at IS NULL
    AND EXISTS (SELECT 1 FROM reservena.users AS u WHERE u.id = user_id AND u.status = 'active'));
GRANT SELECT (user_id, capability) ON reservena.platform_grants TO reservena_runtime;

-- Require active membership in addition to the existing tenant selector.
CREATE POLICY active_member_read ON reservena.businesses AS RESTRICTIVE FOR SELECT TO reservena_runtime
USING (EXISTS (SELECT 1 FROM reservena.auth_memberships AS m WHERE m.business_id = reservena.businesses.id));
CREATE POLICY active_member_read ON reservena.business_memberships AS RESTRICTIVE FOR SELECT TO reservena_runtime
USING (EXISTS (SELECT 1 FROM reservena.auth_memberships AS m WHERE m.business_id = reservena.business_memberships.business_id));
CREATE POLICY active_member_read ON reservena.capacity_pools AS RESTRICTIVE FOR SELECT TO reservena_runtime
USING (EXISTS (SELECT 1 FROM reservena.auth_memberships AS m WHERE m.business_id = reservena.capacity_pools.business_id));
CREATE POLICY active_member_read ON reservena.offerings AS RESTRICTIVE FOR SELECT TO reservena_runtime
USING (EXISTS (SELECT 1 FROM reservena.auth_memberships AS m WHERE m.business_id = reservena.offerings.business_id));
CREATE POLICY active_member_read ON reservena.availability_rules AS RESTRICTIVE FOR SELECT TO reservena_runtime
USING (EXISTS (SELECT 1 FROM reservena.auth_memberships AS m WHERE m.business_id = reservena.availability_rules.business_id));
CREATE POLICY active_member_read ON reservena.availability_exceptions AS RESTRICTIVE FOR SELECT TO reservena_runtime
USING (EXISTS (SELECT 1 FROM reservena.auth_memberships AS m WHERE m.business_id = reservena.availability_exceptions.business_id));
CREATE POLICY active_member_read ON reservena.capacity_buckets AS RESTRICTIVE FOR SELECT TO reservena_runtime
USING (EXISTS (SELECT 1 FROM reservena.auth_memberships AS m WHERE m.business_id = reservena.capacity_buckets.business_id));
CREATE POLICY active_member_read ON reservena.customers AS RESTRICTIVE FOR SELECT TO reservena_runtime
USING (EXISTS (SELECT 1 FROM reservena.auth_memberships AS m WHERE m.business_id = reservena.customers.business_id));
CREATE POLICY active_member_read ON reservena.reservations AS RESTRICTIVE FOR SELECT TO reservena_runtime
USING (EXISTS (SELECT 1 FROM reservena.auth_memberships AS m WHERE m.business_id = reservena.reservations.business_id));
CREATE POLICY active_member_read ON reservena.reservation_allocations AS RESTRICTIVE FOR SELECT TO reservena_runtime
USING (EXISTS (SELECT 1 FROM reservena.auth_memberships AS m WHERE m.business_id = reservena.reservation_allocations.business_id));
CREATE POLICY active_member_read ON reservena.payments AS RESTRICTIVE FOR SELECT TO reservena_runtime
USING (EXISTS (SELECT 1 FROM reservena.auth_memberships AS m WHERE m.business_id = reservena.payments.business_id));
CREATE POLICY active_member_read ON reservena.payment_proofs AS RESTRICTIVE FOR SELECT TO reservena_runtime
USING (EXISTS (SELECT 1 FROM reservena.auth_memberships AS m WHERE m.business_id = reservena.payment_proofs.business_id));
CREATE POLICY active_member_read ON reservena.business_subscriptions AS RESTRICTIVE FOR SELECT TO reservena_runtime
USING (EXISTS (SELECT 1 FROM reservena.auth_memberships AS m WHERE m.business_id = reservena.business_subscriptions.business_id));
CREATE POLICY active_member_read ON reservena.audit_events AS RESTRICTIVE FOR SELECT TO reservena_runtime
USING (EXISTS (SELECT 1 FROM reservena.auth_memberships AS m WHERE m.business_id = reservena.audit_events.business_id));

-- +goose Down
DROP POLICY active_member_read ON reservena.audit_events;
DROP POLICY active_member_read ON reservena.business_subscriptions;
DROP POLICY active_member_read ON reservena.payment_proofs;
DROP POLICY active_member_read ON reservena.payments;
DROP POLICY active_member_read ON reservena.reservation_allocations;
DROP POLICY active_member_read ON reservena.reservations;
DROP POLICY active_member_read ON reservena.customers;
DROP POLICY active_member_read ON reservena.capacity_buckets;
DROP POLICY active_member_read ON reservena.availability_exceptions;
DROP POLICY active_member_read ON reservena.availability_rules;
DROP POLICY active_member_read ON reservena.offerings;
DROP POLICY active_member_read ON reservena.capacity_pools;
DROP POLICY active_member_read ON reservena.business_memberships;
DROP POLICY active_member_read ON reservena.businesses;
REVOKE SELECT (user_id, capability) ON reservena.platform_grants FROM reservena_runtime;
DROP POLICY grant_self_read ON reservena.platform_grants;
REVOKE SELECT (id, display_name, status), INSERT (id, display_name)
ON reservena.users FROM reservena_runtime;
DROP POLICY profile_self_create ON reservena.users;
DROP POLICY profile_self_read ON reservena.users;
DROP VIEW reservena.auth_memberships;
