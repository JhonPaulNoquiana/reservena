-- +goose Up
CREATE TABLE reservena.users (
    id uuid PRIMARY KEY,
    display_name text NOT NULL CHECK (length(btrim(display_name)) BETWEEN 1 AND 150),
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','disabled','anonymized')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE reservena.platform_grants (
    user_id uuid REFERENCES reservena.users(id),
    capability text CHECK (capability = 'super_admin'),
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, capability),
    CHECK (revoked_at IS NULL OR revoked_at >= created_at)
);
CREATE TABLE reservena.businesses (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL CHECK (length(btrim(name)) BETWEEN 1 AND 150),
    slug text NOT NULL UNIQUE CHECK (length(slug) BETWEEN 3 AND 63 AND slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND slug NOT IN ('admin','api','auth','book','businesses','support')),
    description text NOT NULL DEFAULT '',
    contact_email text,
    contact_phone text,
    timezone text NOT NULL DEFAULT 'Asia/Manila' CHECK (length(btrim(timezone)) BETWEEN 1 AND 100),
    currency text NOT NULL DEFAULT 'PHP' CHECK (currency = 'PHP'),
    status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','pending_review','active','suspended')),
    verification_status text NOT NULL DEFAULT 'unverified' CHECK (verification_status IN ('unverified','verified','rejected')),
    branding jsonb NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(branding) = 'object' AND octet_length(branding::text) <= 4096),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (status <> 'active' OR verification_status = 'verified')
);
CREATE TABLE reservena.business_memberships (
    business_id uuid REFERENCES reservena.businesses(id),
    user_id uuid REFERENCES reservena.users(id),
    role text NOT NULL CHECK (role IN ('owner','staff')),
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('invited','active','revoked')),
    can_review_payments boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (business_id, user_id),
    CHECK (role = 'staff' OR NOT can_review_payments)
);
CREATE INDEX business_memberships_user_idx ON reservena.business_memberships (user_id, business_id);
CREATE VIEW reservena.public_businesses WITH (security_barrier = true) AS
SELECT id, slug, name, description, timezone, currency
FROM reservena.businesses WHERE status = 'active' AND verification_status = 'verified';
CREATE TRIGGER touch_updated_at BEFORE UPDATE ON reservena.users
FOR EACH ROW EXECUTE FUNCTION reservena.touch_updated_at();
CREATE TRIGGER touch_updated_at BEFORE UPDATE ON reservena.businesses
FOR EACH ROW EXECUTE FUNCTION reservena.touch_updated_at();
CREATE TRIGGER touch_updated_at BEFORE UPDATE ON reservena.business_memberships
FOR EACH ROW EXECUTE FUNCTION reservena.touch_updated_at();

ALTER TABLE reservena.users ENABLE ROW LEVEL SECURITY;
ALTER TABLE reservena.platform_grants ENABLE ROW LEVEL SECURITY;
ALTER TABLE reservena.businesses ENABLE ROW LEVEL SECURITY;
ALTER TABLE reservena.business_memberships ENABLE ROW LEVEL SECURITY;

-- +goose Down
DROP VIEW reservena.public_businesses;
DROP TABLE reservena.business_memberships;
DROP TABLE reservena.businesses;
DROP TABLE reservena.platform_grants;
DROP TABLE reservena.users;
