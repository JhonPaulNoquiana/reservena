-- +goose Up
REVOKE ALL ON ALL TABLES IN SCHEMA reservena FROM PUBLIC;
GRANT USAGE ON SCHEMA reservena TO reservena_runtime;
GRANT SELECT ON reservena.public_businesses TO reservena_runtime;
-- The runtime still requires verified membership in Go before setting this
-- transaction-local selector. This setting is not an authentication claim.
CREATE POLICY tenant_read ON reservena.businesses FOR SELECT TO reservena_runtime
USING (id = nullif(current_setting('reservena.business_id', true), '')::uuid);
GRANT SELECT ON reservena.businesses TO reservena_runtime;
CREATE POLICY tenant_read ON reservena.business_memberships FOR SELECT TO reservena_runtime
USING (business_id = nullif(current_setting('reservena.business_id', true), '')::uuid);
GRANT SELECT ON reservena.business_memberships TO reservena_runtime;
CREATE POLICY tenant_read ON reservena.capacity_pools FOR SELECT TO reservena_runtime
USING (business_id = nullif(current_setting('reservena.business_id', true), '')::uuid);
GRANT SELECT ON reservena.capacity_pools TO reservena_runtime;
CREATE POLICY tenant_read ON reservena.offerings FOR SELECT TO reservena_runtime
USING (business_id = nullif(current_setting('reservena.business_id', true), '')::uuid);
GRANT SELECT ON reservena.offerings TO reservena_runtime;
CREATE POLICY tenant_read ON reservena.availability_rules FOR SELECT TO reservena_runtime
USING (business_id = nullif(current_setting('reservena.business_id', true), '')::uuid);
GRANT SELECT ON reservena.availability_rules TO reservena_runtime;
CREATE POLICY tenant_read ON reservena.availability_exceptions FOR SELECT TO reservena_runtime
USING (business_id = nullif(current_setting('reservena.business_id', true), '')::uuid);
GRANT SELECT ON reservena.availability_exceptions TO reservena_runtime;
CREATE POLICY tenant_read ON reservena.capacity_buckets FOR SELECT TO reservena_runtime
USING (business_id = nullif(current_setting('reservena.business_id', true), '')::uuid);
GRANT SELECT ON reservena.capacity_buckets TO reservena_runtime;
CREATE POLICY tenant_read ON reservena.customers FOR SELECT TO reservena_runtime
USING (business_id = nullif(current_setting('reservena.business_id', true), '')::uuid);
GRANT SELECT ON reservena.customers TO reservena_runtime;
CREATE POLICY tenant_read ON reservena.reservations FOR SELECT TO reservena_runtime
USING (business_id = nullif(current_setting('reservena.business_id', true), '')::uuid);
GRANT SELECT ON reservena.reservations TO reservena_runtime;
CREATE POLICY tenant_read ON reservena.reservation_allocations FOR SELECT TO reservena_runtime
USING (business_id = nullif(current_setting('reservena.business_id', true), '')::uuid);
GRANT SELECT ON reservena.reservation_allocations TO reservena_runtime;
CREATE POLICY tenant_read ON reservena.payments FOR SELECT TO reservena_runtime
USING (business_id = nullif(current_setting('reservena.business_id', true), '')::uuid);
GRANT SELECT ON reservena.payments TO reservena_runtime;
CREATE POLICY tenant_read ON reservena.payment_proofs FOR SELECT TO reservena_runtime
USING (business_id = nullif(current_setting('reservena.business_id', true), '')::uuid);
GRANT SELECT ON reservena.payment_proofs TO reservena_runtime;
CREATE POLICY tenant_read ON reservena.business_subscriptions FOR SELECT TO reservena_runtime
USING (business_id = nullif(current_setting('reservena.business_id', true), '')::uuid);
GRANT SELECT ON reservena.business_subscriptions TO reservena_runtime;
CREATE POLICY tenant_read ON reservena.audit_events FOR SELECT TO reservena_runtime
USING (business_id = nullif(current_setting('reservena.business_id', true), '')::uuid);
GRANT SELECT ON reservena.audit_events TO reservena_runtime;

-- +goose Down
REVOKE SELECT ON reservena.audit_events FROM reservena_runtime;
DROP POLICY tenant_read ON reservena.audit_events;
REVOKE SELECT ON reservena.business_subscriptions FROM reservena_runtime;
DROP POLICY tenant_read ON reservena.business_subscriptions;
REVOKE SELECT ON reservena.payment_proofs FROM reservena_runtime;
DROP POLICY tenant_read ON reservena.payment_proofs;
REVOKE SELECT ON reservena.payments FROM reservena_runtime;
DROP POLICY tenant_read ON reservena.payments;
REVOKE SELECT ON reservena.reservation_allocations FROM reservena_runtime;
DROP POLICY tenant_read ON reservena.reservation_allocations;
REVOKE SELECT ON reservena.reservations FROM reservena_runtime;
DROP POLICY tenant_read ON reservena.reservations;
REVOKE SELECT ON reservena.customers FROM reservena_runtime;
DROP POLICY tenant_read ON reservena.customers;
REVOKE SELECT ON reservena.capacity_buckets FROM reservena_runtime;
DROP POLICY tenant_read ON reservena.capacity_buckets;
REVOKE SELECT ON reservena.availability_exceptions FROM reservena_runtime;
DROP POLICY tenant_read ON reservena.availability_exceptions;
REVOKE SELECT ON reservena.availability_rules FROM reservena_runtime;
DROP POLICY tenant_read ON reservena.availability_rules;
REVOKE SELECT ON reservena.offerings FROM reservena_runtime;
DROP POLICY tenant_read ON reservena.offerings;
REVOKE SELECT ON reservena.capacity_pools FROM reservena_runtime;
DROP POLICY tenant_read ON reservena.capacity_pools;
REVOKE SELECT ON reservena.business_memberships FROM reservena_runtime;
DROP POLICY tenant_read ON reservena.business_memberships;
REVOKE SELECT ON reservena.businesses FROM reservena_runtime;
DROP POLICY tenant_read ON reservena.businesses;
REVOKE SELECT ON reservena.public_businesses FROM reservena_runtime;
REVOKE USAGE ON SCHEMA reservena FROM reservena_runtime;
