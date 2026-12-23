-- +goose Up
CREATE TABLE reservena.customers (
    business_id uuid REFERENCES reservena.businesses(id),
    id uuid DEFAULT gen_random_uuid(),
    user_id uuid REFERENCES reservena.users(id),
    name text NOT NULL CHECK (length(btrim(name)) BETWEEN 1 AND 150),
    email text CHECK (email IS NULL OR (length(email) BETWEEN 3 AND 254 AND email = lower(btrim(email)))),
    phone text CHECK (phone IS NULL OR phone ~ '^\+[1-9][0-9]{6,14}$'),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (business_id,id),
    CHECK (email IS NOT NULL OR phone IS NOT NULL)
);
CREATE INDEX customers_email_idx ON reservena.customers (business_id,email) WHERE email IS NOT NULL;
CREATE INDEX customers_phone_idx ON reservena.customers (business_id,phone) WHERE phone IS NOT NULL;
CREATE INDEX customers_user_idx ON reservena.customers (user_id) WHERE user_id IS NOT NULL;
CREATE TABLE reservena.reservations (
    business_id uuid,
    id uuid DEFAULT gen_random_uuid(),
    customer_id uuid NOT NULL,
    offering_id uuid NOT NULL,
    pool_id uuid NOT NULL,
    primary_bucket_id uuid NOT NULL,
    booking_intent_id uuid NOT NULL,
    reference text NOT NULL UNIQUE CHECK (reference ~ '^[A-Z0-9]{8,32}$'),
    service_date date NOT NULL CHECK (isfinite(service_date)),
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL CHECK (isfinite(starts_at) AND isfinite(ends_at) AND ends_at > starts_at),
    timezone text NOT NULL CHECK (length(btrim(timezone)) BETWEEN 1 AND 100),
    quantity integer NOT NULL CHECK (quantity BETWEEN 1 AND 10000),
    unit_price_centavos bigint NOT NULL CHECK (unit_price_centavos BETWEEN 0 AND 100000000000),
    total_centavos bigint NOT NULL CHECK (total_centavos = unit_price_centavos * quantity),
    deposit_centavos bigint NOT NULL CHECK (deposit_centavos BETWEEN 0 AND total_centavos),
    currency text NOT NULL DEFAULT 'PHP' CHECK (currency='PHP'),
    status text NOT NULL CHECK (status IN ('pending_payment','pending_verification','confirmed','completed','cancelled','expired','rejected')),
    hold_expires_at timestamptz,
    cancellation_policy jsonb NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(cancellation_policy)='object' AND octet_length(cancellation_policy::text)<=4096),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (business_id,id),
    UNIQUE (business_id,booking_intent_id),
    UNIQUE (business_id,id,pool_id),
    FOREIGN KEY (business_id,customer_id) REFERENCES reservena.customers(business_id,id),
    FOREIGN KEY (business_id,offering_id,pool_id) REFERENCES reservena.offerings(business_id,id,pool_id),
    FOREIGN KEY (business_id,primary_bucket_id,pool_id) REFERENCES reservena.capacity_buckets(business_id,id,pool_id),
    CHECK (hold_expires_at IS NULL OR (hold_expires_at > created_at AND hold_expires_at <= starts_at)),
    CHECK (status NOT IN ('pending_payment','pending_verification') OR (hold_expires_at IS NOT NULL AND deposit_centavos>0))
);
CREATE INDEX reservations_customer_idx ON reservena.reservations (business_id,customer_id);
CREATE INDEX reservations_offering_idx ON reservena.reservations (business_id,offering_id,pool_id);
CREATE INDEX reservations_bucket_idx ON reservena.reservations (business_id,primary_bucket_id,pool_id);
CREATE INDEX reservations_status_date_idx ON reservena.reservations (business_id,status,service_date,id);
CREATE INDEX reservations_expiring_idx ON reservena.reservations (hold_expires_at,business_id,id) WHERE status IN ('pending_payment','pending_verification');
CREATE TABLE reservena.reservation_allocations (
    business_id uuid,
    reservation_id uuid,
    bucket_id uuid,
    pool_id uuid NOT NULL,
    units integer NOT NULL CHECK (units BETWEEN 1 AND 1000000),
    created_at timestamptz NOT NULL DEFAULT now(),
    released_at timestamptz CHECK (released_at IS NULL OR released_at >= created_at),
    PRIMARY KEY (business_id,reservation_id,bucket_id),
    FOREIGN KEY (business_id,reservation_id,pool_id) REFERENCES reservena.reservations(business_id,id,pool_id),
    FOREIGN KEY (business_id,bucket_id,pool_id) REFERENCES reservena.capacity_buckets(business_id,id,pool_id)
);
CREATE INDEX reservation_allocations_bucket_idx ON reservena.reservation_allocations (business_id,bucket_id,pool_id);
CREATE TABLE reservena.guest_tracking_tokens (
    business_id uuid,
    id uuid DEFAULT gen_random_uuid(),
    reservation_id uuid NOT NULL,
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash)=32),
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL CHECK (isfinite(expires_at) AND expires_at > created_at),
    revoked_at timestamptz CHECK (revoked_at IS NULL OR revoked_at >= created_at),
    PRIMARY KEY (business_id,id),
    FOREIGN KEY (business_id,reservation_id) REFERENCES reservena.reservations(business_id,id)
);
CREATE INDEX guest_tracking_tokens_reservation_idx ON reservena.guest_tracking_tokens (business_id,reservation_id);
CREATE TRIGGER touch_updated_at BEFORE UPDATE ON reservena.customers
FOR EACH ROW EXECUTE FUNCTION reservena.touch_updated_at();
CREATE TRIGGER touch_updated_at BEFORE UPDATE ON reservena.reservations
FOR EACH ROW EXECUTE FUNCTION reservena.touch_updated_at();

ALTER TABLE reservena.customers ENABLE ROW LEVEL SECURITY;
ALTER TABLE reservena.reservations ENABLE ROW LEVEL SECURITY;
ALTER TABLE reservena.reservation_allocations ENABLE ROW LEVEL SECURITY;
ALTER TABLE reservena.guest_tracking_tokens ENABLE ROW LEVEL SECURITY;

-- +goose Down
DROP TABLE reservena.guest_tracking_tokens;
DROP TABLE reservena.reservation_allocations;
DROP TABLE reservena.reservations;
DROP TABLE reservena.customers;
