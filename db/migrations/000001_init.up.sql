CREATE TABLE organizations (
    id CHAR(36) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(120) NOT NULL UNIQUE,
    status VARCHAR(32) NOT NULL DEFAULT 'active',
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);

CREATE TABLE users (
    id CHAR(36) PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    full_name VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'active',
    last_login_at DATETIME NULL,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);

CREATE TABLE organization_memberships (
    id CHAR(36) PRIMARY KEY,
    organization_id CHAR(36) NOT NULL,
    user_id CHAR(36) NOT NULL,
    role ENUM('ADMIN', 'STAFF', 'VIEWER') NOT NULL,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    CONSTRAINT fk_membership_organization FOREIGN KEY (organization_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT fk_membership_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT uq_membership_org_user UNIQUE (organization_id, user_id)
);

CREATE TABLE invitations (
    id CHAR(36) PRIMARY KEY,
    organization_id CHAR(36) NOT NULL,
    email VARCHAR(255) NOT NULL,
    role ENUM('ADMIN', 'STAFF', 'VIEWER') NOT NULL,
    token_hash CHAR(64) NOT NULL UNIQUE,
    invited_by CHAR(36) NOT NULL,
    expires_at DATETIME NOT NULL,
    accepted_at DATETIME NULL,
    created_at DATETIME NOT NULL,
    CONSTRAINT fk_invitation_organization FOREIGN KEY (organization_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT fk_invitation_inviter FOREIGN KEY (invited_by) REFERENCES users(id) ON DELETE CASCADE,
    INDEX idx_invitations_org_email (organization_id, email)
);

CREATE TABLE subscriptions (
    id CHAR(36) PRIMARY KEY,
    organization_id CHAR(36) NOT NULL UNIQUE,
    plan VARCHAR(64) NOT NULL,
    status VARCHAR(32) NOT NULL,
    seats INT NOT NULL DEFAULT 1,
    renews_at DATETIME NULL,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    CONSTRAINT fk_subscription_organization FOREIGN KEY (organization_id) REFERENCES organizations(id) ON DELETE CASCADE
);

CREATE TABLE feature_flags (
    id CHAR(36) PRIMARY KEY,
    organization_id CHAR(36) NOT NULL,
    flag_key VARCHAR(120) NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    CONSTRAINT fk_feature_flag_organization FOREIGN KEY (organization_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT uq_feature_flag_org_key UNIQUE (organization_id, flag_key)
);

CREATE TABLE audit_logs (
    id CHAR(36) PRIMARY KEY,
    organization_id CHAR(36) NOT NULL,
    actor_user_id CHAR(36) NOT NULL,
    action VARCHAR(120) NOT NULL,
    entity_type VARCHAR(80) NOT NULL,
    entity_id CHAR(36) NOT NULL,
    metadata JSON NOT NULL,
    created_at DATETIME NOT NULL,
    CONSTRAINT fk_audit_organization FOREIGN KEY (organization_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT fk_audit_actor FOREIGN KEY (actor_user_id) REFERENCES users(id) ON DELETE CASCADE,
    INDEX idx_audit_org_created (organization_id, created_at)
);

CREATE TABLE webhook_endpoints (
    id CHAR(36) PRIMARY KEY,
    organization_id CHAR(36) NOT NULL,
    url VARCHAR(500) NOT NULL,
    secret VARCHAR(120) NOT NULL,
    subscribed_to VARCHAR(500) NOT NULL,
    created_at DATETIME NOT NULL,
    CONSTRAINT fk_webhook_organization FOREIGN KEY (organization_id) REFERENCES organizations(id) ON DELETE CASCADE,
    INDEX idx_webhook_org_created (organization_id, created_at)
);
