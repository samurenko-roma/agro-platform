CREATE TABLE iam.organizations
(
    id         UUID PRIMARY KEY,
    name       VARCHAR(255) NOT NULL,
    tax_id     VARCHAR(50),
    address    TEXT,
    phone      VARCHAR(50),
    email      VARCHAR(255),
    is_active  BOOLEAN     NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_iam_organizations_tax_id ON iam.organizations (tax_id);
CREATE INDEX idx_iam_organizations_is_active ON iam.organizations (is_active);