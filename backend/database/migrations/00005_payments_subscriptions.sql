-- +goose Up
CREATE TABLE reservena.payments (
    business_id uuid,
    id uuid DEFAULT gen_random_uuid(),
    reservation_id uuid NOT NULL,
    method text CHECK (method IN ('gcash','maya')),
    status text NOT NULL CHECK (status IN ('not_required','unpaid','submitted','verified','rejected','refund_due','refunded')),
    amount_centavos bigint NOT NULL DEFAULT 0 CHECK (amount_centavos BETWEEN 0 AND 1000000000000000),
    refund_centavos bigint NOT NULL DEFAULT 0 CHECK (refund_centavos BETWEEN 0 AND amount_centavos),
    currency text NOT NULL DEFAULT 'PHP' CHECK (currency='PHP'),
    reference text CHECK (reference IS NULL OR (reference ~ '^[A-Z0-9_-]{1,100}$' AND method IS NOT NULL)),
    submitted_at timestamptz,
    reviewed_at timestamptz,
    reviewer_id uuid,
    rejection_reason text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (business_id,id),
    UNIQUE (business_id,reservation_id),
    UNIQUE (business_id,method,reference),
    FOREIGN KEY (business_id,reservation_id) REFERENCES reservena.reservations(business_id,id),
    FOREIGN KEY (business_id,reviewer_id) REFERENCES reservena.business_memberships(business_id,user_id),
    CHECK (status <> 'submitted' OR (method IS NOT NULL AND submitted_at IS NOT NULL)),
    CHECK ((status IN ('verified','rejected','refund_due','refunded')) = (reviewed_at IS NOT NULL AND reviewer_id IS NOT NULL)),
    CHECK ((reviewed_at IS NULL) = (reviewer_id IS NULL)),
    CHECK (status NOT IN ('verified','refund_due','refunded') OR (method IS NOT NULL AND reference IS NOT NULL AND amount_centavos>0)),
    CHECK (status <> 'verified' OR submitted_at IS NOT NULL),
    CHECK (status <> 'rejected' OR (rejection_reason IS NOT NULL AND length(btrim(rejection_reason)) BETWEEN 1 AND 500)),
    CHECK (status <> 'not_required' OR (method IS NULL AND amount_centavos=0 AND submitted_at IS NULL)),
    CHECK ((status IN ('refund_due','refunded')) = (refund_centavos>0)),
    CHECK (reviewed_at IS NULL OR submitted_at IS NULL OR reviewed_at >= submitted_at)
);
CREATE INDEX payments_reviewer_idx ON reservena.payments (business_id,reviewer_id) WHERE reviewer_id IS NOT NULL;
CREATE INDEX payments_pending_idx ON reservena.payments (business_id,submitted_at,id) WHERE status='submitted';
CREATE TABLE reservena.payment_proofs (
    business_id uuid,
    id uuid DEFAULT gen_random_uuid(),
    payment_id uuid NOT NULL,
    object_key text NOT NULL UNIQUE CHECK (object_key ~ '^[A-Za-z0-9_-]+(/[A-Za-z0-9_.-]+)+$' AND object_key !~ '(^|/)\.{1,2}(/|$)' AND length(object_key)<=500),
    content_type text NOT NULL CHECK (content_type IN ('image/jpeg','image/png','application/pdf')),
    size_bytes integer NOT NULL CHECK (size_bytes BETWEEN 1 AND 5242880),
    sha256 bytea NOT NULL CHECK (octet_length(sha256)=32),
    submitted_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (business_id,id),
    FOREIGN KEY (business_id,payment_id) REFERENCES reservena.payments(business_id,id)
);
CREATE INDEX payment_proofs_payment_idx ON reservena.payment_proofs (business_id,payment_id,submitted_at);
CREATE TABLE reservena.subscription_plans (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    code text NOT NULL UNIQUE CHECK (code ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    name text NOT NULL CHECK (btrim(name)<>''),
    price_centavos bigint NOT NULL CHECK (price_centavos BETWEEN 0 AND 100000000000),
    currency text NOT NULL DEFAULT 'PHP' CHECK (currency='PHP'),
    interval_months smallint NOT NULL CHECK (interval_months BETWEEN 1 AND 12),
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE reservena.business_subscriptions (
    business_id uuid REFERENCES reservena.businesses(id),
    id uuid DEFAULT gen_random_uuid(),
    plan_id uuid NOT NULL REFERENCES reservena.subscription_plans(id),
    status text NOT NULL CHECK (status IN ('trial','active','past_due','suspended','cancelled')),
    period_start timestamptz NOT NULL,
    period_end timestamptz NOT NULL CHECK (isfinite(period_start) AND isfinite(period_end) AND period_end>period_start),
    trial_ends_at timestamptz CHECK (trial_ends_at > period_start AND trial_ends_at <= period_end),
    grace_ends_at timestamptz CHECK (isfinite(grace_ends_at) AND grace_ends_at > period_end),
    price_centavos bigint NOT NULL CHECK (price_centavos BETWEEN 0 AND 100000000000),
    currency text NOT NULL DEFAULT 'PHP' CHECK (currency='PHP'),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (business_id,id),
    CHECK (status<>'trial' OR trial_ends_at IS NOT NULL)
);
CREATE INDEX business_subscriptions_lookup_idx ON reservena.business_subscriptions (business_id,period_end DESC);
CREATE INDEX business_subscriptions_plan_idx ON reservena.business_subscriptions (plan_id);
CREATE TRIGGER touch_updated_at BEFORE UPDATE ON reservena.payments
FOR EACH ROW EXECUTE FUNCTION reservena.touch_updated_at();
CREATE TRIGGER touch_updated_at BEFORE UPDATE ON reservena.subscription_plans
FOR EACH ROW EXECUTE FUNCTION reservena.touch_updated_at();
CREATE TRIGGER touch_updated_at BEFORE UPDATE ON reservena.business_subscriptions
FOR EACH ROW EXECUTE FUNCTION reservena.touch_updated_at();

ALTER TABLE reservena.payments ENABLE ROW LEVEL SECURITY;
ALTER TABLE reservena.payment_proofs ENABLE ROW LEVEL SECURITY;
ALTER TABLE reservena.subscription_plans ENABLE ROW LEVEL SECURITY;
ALTER TABLE reservena.business_subscriptions ENABLE ROW LEVEL SECURITY;

-- +goose Down
DROP TABLE reservena.business_subscriptions;
DROP TABLE reservena.subscription_plans;
DROP TABLE reservena.payment_proofs;
DROP TABLE reservena.payments;
