CREATE TABLE iam.memberships
(
    id              UUID PRIMARY KEY,
    user_id         UUID        NOT NULL REFERENCES iam.users (id) ON DELETE CASCADE,
    organization_id UUID        NOT NULL REFERENCES iam.organizations (id) ON DELETE CASCADE,
    role            VARCHAR(50) NOT NULL,
    is_active       BOOLEAN     NOT NULL DEFAULT true,
    joined_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, organization_id)
);

CREATE INDEX idx_iam_memberships_user_id ON iam.memberships (user_id);
CREATE INDEX idx_iam_memberships_organization_id ON iam.memberships (organization_id);
CREATE INDEX idx_iam_memberships_role ON iam.memberships (role);