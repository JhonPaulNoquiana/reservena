-- +goose Up
CREATE TABLE reservena.capacity_pools (
    business_id uuid REFERENCES reservena.businesses(id),
    id uuid DEFAULT gen_random_uuid(),
    name text NOT NULL CHECK (btrim(name) <> ''),
    mode text NOT NULL CHECK (mode IN ('daily','slot')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (business_id, id),
    UNIQUE (business_id, id, mode)
);
CREATE TABLE reservena.offerings (
    business_id uuid,
    id uuid DEFAULT gen_random_uuid(),
    pool_id uuid NOT NULL,
    kind text NOT NULL CHECK (kind IN ('product','service')),
    name text NOT NULL CHECK (btrim(name) <> ''),
    description text NOT NULL DEFAULT '',
    price_centavos bigint NOT NULL CHECK (price_centavos BETWEEN 0 AND 100000000000),
    currency text NOT NULL DEFAULT 'PHP' CHECK (currency = 'PHP'),
    deposit_type text NOT NULL DEFAULT 'none' CHECK (deposit_type IN ('none','fixed','percent')),
    deposit_centavos bigint NOT NULL DEFAULT 0 CHECK (deposit_centavos BETWEEN 0 AND price_centavos),
    deposit_basis_points integer NOT NULL DEFAULT 0 CHECK (deposit_basis_points BETWEEN 0 AND 10000),
    active boolean NOT NULL DEFAULT true,
    reservable boolean NOT NULL DEFAULT true,
    min_quantity integer NOT NULL DEFAULT 1 CHECK (min_quantity BETWEEN 1 AND 10000),
    max_quantity integer NOT NULL DEFAULT 10000 CHECK (max_quantity BETWEEN min_quantity AND 10000),
    capacity_per_unit integer NOT NULL DEFAULT 1 CHECK (capacity_per_unit BETWEEN 1 AND 10000),
    lead_minutes integer NOT NULL DEFAULT 0 CHECK (lead_minutes BETWEEN 0 AND 525600),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (business_id,id),
    UNIQUE (business_id,id,pool_id),
    FOREIGN KEY (business_id,pool_id) REFERENCES reservena.capacity_pools(business_id,id),
    CHECK ((deposit_type='none' AND deposit_centavos=0 AND deposit_basis_points=0)
        OR (deposit_type='fixed' AND deposit_centavos>0 AND deposit_basis_points=0)
        OR (deposit_type='percent' AND price_centavos>0 AND deposit_centavos=0 AND deposit_basis_points>0))
);
CREATE INDEX offerings_pool_idx ON reservena.offerings (business_id,pool_id);
CREATE INDEX offerings_active_idx ON reservena.offerings (business_id,name,id) WHERE active AND reservable;
CREATE TABLE reservena.availability_rules (
    business_id uuid,
    pool_id uuid,
    weekday smallint CHECK (weekday BETWEEN 1 AND 7),
    opens_at time CHECK (opens_at < time '24:00'),
    closes_at time NOT NULL CHECK (closes_at > opens_at),
    capacity integer NOT NULL CHECK (capacity BETWEEN 1 AND 1000000),
    PRIMARY KEY (business_id,pool_id,weekday,opens_at),
    FOREIGN KEY (business_id,pool_id) REFERENCES reservena.capacity_pools(business_id,id)
);
CREATE TABLE reservena.availability_exceptions (
    business_id uuid,
    pool_id uuid,
    service_date date CHECK (isfinite(service_date)),
    closed boolean NOT NULL,
    capacity integer,
    PRIMARY KEY (business_id,pool_id,service_date),
    FOREIGN KEY (business_id,pool_id) REFERENCES reservena.capacity_pools(business_id,id),
    CHECK ((closed AND capacity IS NULL) OR (NOT closed AND capacity IS NOT NULL AND capacity BETWEEN 1 AND 1000000))
);
CREATE TABLE reservena.capacity_buckets (
    business_id uuid,
    id uuid DEFAULT gen_random_uuid(),
    pool_id uuid NOT NULL,
    mode text NOT NULL,
    service_date date NOT NULL CHECK (isfinite(service_date)),
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL CHECK (isfinite(starts_at) AND isfinite(ends_at) AND ends_at > starts_at),
    capacity integer NOT NULL CHECK (capacity BETWEEN 0 AND 1000000),
    allocated_units integer NOT NULL DEFAULT 0 CHECK (allocated_units BETWEEN 0 AND capacity),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (business_id,id),
    UNIQUE (business_id,id,pool_id),
    UNIQUE (business_id,pool_id,starts_at),
    FOREIGN KEY (business_id,pool_id,mode) REFERENCES reservena.capacity_pools(business_id,id,mode)
);
CREATE UNIQUE INDEX capacity_buckets_daily_idx ON reservena.capacity_buckets (business_id,pool_id,service_date) WHERE mode='daily';
CREATE INDEX capacity_buckets_date_idx ON reservena.capacity_buckets (business_id,pool_id,service_date);
CREATE TRIGGER touch_updated_at BEFORE UPDATE ON reservena.capacity_pools
FOR EACH ROW EXECUTE FUNCTION reservena.touch_updated_at();
CREATE TRIGGER touch_updated_at BEFORE UPDATE ON reservena.offerings
FOR EACH ROW EXECUTE FUNCTION reservena.touch_updated_at();
CREATE TRIGGER touch_updated_at BEFORE UPDATE ON reservena.capacity_buckets
FOR EACH ROW EXECUTE FUNCTION reservena.touch_updated_at();

ALTER TABLE reservena.capacity_pools ENABLE ROW LEVEL SECURITY;
ALTER TABLE reservena.offerings ENABLE ROW LEVEL SECURITY;
ALTER TABLE reservena.availability_rules ENABLE ROW LEVEL SECURITY;
ALTER TABLE reservena.availability_exceptions ENABLE ROW LEVEL SECURITY;
ALTER TABLE reservena.capacity_buckets ENABLE ROW LEVEL SECURITY;

-- +goose Down
DROP TABLE reservena.capacity_buckets;
DROP TABLE reservena.availability_exceptions;
DROP TABLE reservena.availability_rules;
DROP TABLE reservena.offerings;
DROP TABLE reservena.capacity_pools;
