-- +goose Up
CREATE TABLE reservena.audit_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    business_id uuid REFERENCES reservena.businesses(id),
    actor_id uuid REFERENCES reservena.users(id),
    action text NOT NULL CHECK (action ~ '^[a-z][a-z0-9_.]{0,79}$'),
    resource_type text NOT NULL CHECK (resource_type ~ '^[a-z][a-z0-9_]{0,79}$'),
    resource_id uuid,
    request_id text CHECK (request_id ~ '^[A-Za-z0-9_-]{8,64}$'),
    outcome text NOT NULL CHECK (outcome IN ('success','failure')),
    reason_code text CHECK (reason_code ~ '^[a-z][a-z0-9_]{0,79}$'),
    occurred_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_events_tenant_time_idx ON reservena.audit_events (business_id,occurred_at DESC,id);
CREATE INDEX audit_events_actor_idx ON reservena.audit_events (actor_id) WHERE actor_id IS NOT NULL;
CREATE TABLE reservena.idempotency_records (
    business_id uuid REFERENCES reservena.businesses(id),
    principal_hash bytea CHECK (octet_length(principal_hash)=32),
    operation text CHECK (operation ~ '^[a-z][a-z0-9_.]{0,79}$'),
    key_hash bytea CHECK (octet_length(key_hash)=32),
    request_hash bytea NOT NULL CHECK (octet_length(request_hash)=32),
    reservation_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL CHECK (isfinite(expires_at) AND expires_at > created_at),
    PRIMARY KEY (business_id,principal_hash,operation,key_hash),
    FOREIGN KEY (business_id,reservation_id) REFERENCES reservena.reservations(business_id,id)
);
CREATE INDEX idempotency_records_expiry_idx ON reservena.idempotency_records (expires_at);
CREATE INDEX idempotency_records_reservation_idx ON reservena.idempotency_records (business_id,reservation_id) WHERE reservation_id IS NOT NULL;

ALTER TABLE reservena.audit_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE reservena.idempotency_records ENABLE ROW LEVEL SECURITY;

-- +goose Down
DROP TABLE reservena.idempotency_records;
DROP TABLE reservena.audit_events;
