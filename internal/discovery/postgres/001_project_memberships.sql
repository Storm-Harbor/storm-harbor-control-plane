BEGIN;

CREATE SCHEMA storm_discovery;

CREATE TABLE storm_discovery.project_memberships (
    organization_id text COLLATE "C" NOT NULL CHECK (organization_id ~ '^[A-Za-z0-9][A-Za-z0-9._:-]{0,127}$'),
    project_id text COLLATE "C" NOT NULL CHECK (project_id ~ '^[A-Za-z0-9][A-Za-z0-9._:-]{0,127}$'),
    actor_ref text COLLATE "C" NOT NULL CHECK (length(actor_ref) <= 63 AND actor_ref ~ '^[a-z][a-z0-9]*(-[a-z0-9]+)*$'),
    discovery_allowed boolean NOT NULL DEFAULT false,
    valid_from timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    PRIMARY KEY (organization_id, project_id, actor_ref),
    CHECK (isfinite(valid_from) AND isfinite(expires_at) AND valid_from < expires_at),
    CHECK (revoked_at IS NULL OR isfinite(revoked_at))
);

COMMIT;
