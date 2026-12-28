CREATE TABLE orders (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    unit_id UUID NOT NULL REFERENCES units(id),
    resident_id UUID REFERENCES residents(id),
    received_by UUID NOT NULL REFERENCES memberships(id),
    origin VARCHAR(120) NOT NULL,
    tracking_code VARCHAR(120),
    status VARCHAR(24) NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'DELIVERED', 'CANCELED')),
    receiver_name VARCHAR(255),
    receiver_doc VARCHAR(64),
    delivered_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_orders_tenant_status_created_at ON orders (tenant_id, status, created_at);
