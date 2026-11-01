CREATE TABLE iam.users
(
    id                      UUID PRIMARY KEY,
    email                   VARCHAR(255) NOT NULL UNIQUE,
    username                VARCHAR(100) NOT NULL UNIQUE,
    password                VARCHAR(255) NOT NULL,
    first_name              VARCHAR(100),
    last_name               VARCHAR(100),
    phone                   VARCHAR(50),

    current_organization_id UUID REFERENCES iam.organizations (id) ON DELETE SET NULL,

    role                    VARCHAR(50)  NOT NULL DEFAULT 'client',
    status                  VARCHAR(50)  NOT NULL DEFAULT 'active',

    last_login              TIMESTAMPTZ,
    created_at              TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_users_status CHECK (status IN ('active', 'inactive', 'blocked'))
);

CREATE INDEX idx_iam_users_email ON iam.users (email);
CREATE INDEX idx_iam_users_username ON iam.users (username);
CREATE INDEX idx_iam_users_role ON iam.users (role);
CREATE INDEX idx_iam_users_status ON iam.users (status);
CREATE INDEX idx_iam_users_current_organization_id ON iam.users (current_organization_id);