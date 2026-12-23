-- name: GetPublicBusinessBySlug :one
SELECT id, slug, name, description, timezone, currency
FROM reservena.public_businesses WHERE slug = sqlc.arg(slug);

-- name: GetBusinessMembership :one
SELECT business_id, user_id, role, status, can_review_payments
FROM reservena.business_memberships
WHERE business_id = sqlc.arg(business_id) AND user_id = sqlc.arg(user_id);

-- name: GetOffering :one
SELECT business_id, id, pool_id, kind, name, description, price_centavos, currency,
       deposit_type, deposit_centavos, deposit_basis_points, active, reservable,
       min_quantity, max_quantity, capacity_per_unit, lead_minutes, created_at, updated_at
FROM reservena.offerings WHERE business_id = sqlc.arg(business_id) AND id = sqlc.arg(id);

-- name: GetReservation :one
SELECT business_id, id, customer_id, offering_id, pool_id, primary_bucket_id, booking_intent_id,
       reference, service_date, starts_at, ends_at, timezone, quantity, unit_price_centavos,
       total_centavos, deposit_centavos, currency, status, hold_expires_at, cancellation_policy,
       created_at, updated_at
FROM reservena.reservations WHERE business_id = sqlc.arg(business_id) AND id = sqlc.arg(id);

-- name: GetCapacityBucket :one
SELECT business_id, id, pool_id, mode, service_date, starts_at, ends_at, capacity,
       allocated_units, created_at, updated_at
FROM reservena.capacity_buckets WHERE business_id = sqlc.arg(business_id) AND id = sqlc.arg(id);

-- name: TryAllocateCapacity :one
-- Foundation proof only. Runtime has no grant for this update. A future booking
-- transaction must also write its reservation and allocations before commit.
UPDATE reservena.capacity_buckets
SET allocated_units = allocated_units + sqlc.arg(units)::integer
WHERE business_id = sqlc.arg(business_id) AND id = sqlc.arg(id)
  AND sqlc.arg(units)::integer BETWEEN 1 AND capacity - allocated_units
RETURNING allocated_units;
